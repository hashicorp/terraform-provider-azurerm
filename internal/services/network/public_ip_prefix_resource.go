// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/edgezones"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/customipprefixes"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/publicipprefixes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

//go:generate go run ../../tools/generator-tests resourceidentity

func resourcePublicIpPrefix() *pluginsdk.Resource {
	r := &pluginsdk.Resource{
		Create:   resourcePublicIpPrefixCreate,
		Read:     resourcePublicIpPrefixRead,
		Update:   resourcePublicIpPrefixUpdate,
		Delete:   resourcePublicIpPrefixDelete,
		Importer: pluginsdk.ImporterValidatingIdentity(&publicipprefixes.PublicIPPrefixId{}),

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&publicipprefixes.PublicIPPrefixId{}),
		},

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Type:         pluginsdk.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},

			"location": commonschema.Location(),

			"resource_group_name": commonschema.ResourceGroupName(),

			"custom_ip_prefix_id": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: customipprefixes.ValidateCustomIPPrefixID,
			},

			"edge_zone": commonschema.EdgeZoneOptionalForceNew(),

			"sku": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				Default:      string(publicipprefixes.PublicIPPrefixSkuNameStandard),
				ValidateFunc: validation.StringInSlice(publicipprefixes.PossibleValuesForPublicIPPrefixSkuName(), false),
			},

			"sku_tier": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				Default:      string(publicipprefixes.PublicIPPrefixSkuTierRegional),
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice(publicipprefixes.PossibleValuesForPublicIPPrefixSkuTier(), false),
			},

			"prefix_length": {
				Type:         pluginsdk.TypeInt,
				Optional:     true,
				Default:      28,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 127),
			},

			"ip_version": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				Default:      string(publicipprefixes.IPVersionIPvFour),
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice(publicipprefixes.PossibleValuesForIPVersion(), false),
			},

			"zones": commonschema.ZonesMultipleOptionalForceNew(),

			"ip_prefix": {
				Type:     pluginsdk.TypeString,
				Computed: true,
			},

			"tags": commonschema.Tags(),
		},

		CustomizeDiff: pluginsdk.CustomDiffWithAll(
			pluginsdk.CustomizeDiffShim(func(_ context.Context, d *pluginsdk.ResourceDiff, _ any) error {
				skuTier := d.Get("sku_tier").(string)
				sku := d.Get("sku").(string)
				if strings.EqualFold(skuTier, string(publicipprefixes.PublicIPPrefixSkuTierGlobal)) && !strings.EqualFold(sku, string(publicipprefixes.PublicIPPrefixSkuNameStandard)) {
					return errors.New("`sku` must be set to `Standard` when `sku_tier` is set to `Global`")
				}
				return nil
			}),
		),
	}

	if !features.SixPointOh() {
		// A recreated Public IP Prefix is allocated a different IP range, so to avoid unexpectedly replacing an existing
		// Public IP Prefix which is already within an Edge Zone (e.g. one which has been imported), omitting `edge_zone`
		// from the configuration is ignored rather than forcing a new resource. Changing between Edge Zones still forces a new resource.
		r.Schema["edge_zone"] = &pluginsdk.Schema{
			Description:  "The Edge Zone within the Azure Region to deploy to.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			StateFunc:    edgezones.StateFunc,
			DiffSuppressFunc: func(k, old, new string, d *pluginsdk.ResourceData) bool {
				if old != "" && new == "" && d != nil {
					rawConfig := d.GetRawConfig()
					if !rawConfig.IsNull() && rawConfig.IsKnown() && rawConfig.Type().IsObjectType() && rawConfig.Type().HasAttribute("edge_zone") && rawConfig.GetAttr("edge_zone").IsNull() {
						return true
					}
				}

				return edgezones.DiffSuppressFunc(k, old, new, d)
			},
		}
	}

	return r
}

func resourcePublicIpPrefixCreate(d *pluginsdk.ResourceData, meta any) error {
	client := meta.(*clients.Client).Network.PublicIPPrefixes
	subscriptionId := meta.(*clients.Client).Account.SubscriptionId
	ctx, cancel := timeouts.ForCreate(meta.(*clients.Client).StopContext, d)
	defer cancel()

	id := publicipprefixes.NewPublicIPPrefixID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	if !meta.(*clients.Client).Features.SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
		existing, err := client.Get(ctx, id, publicipprefixes.DefaultGetOperationOptions())
		if err != nil {
			if !response.WasNotFound(existing.HttpResponse) {
				return fmt.Errorf("checking for presence of existing %s: %s", id, err)
			}
		}
		if !response.WasNotFound(existing.HttpResponse) {
			return tf.ImportAsExistsError("azurerm_public_ip_prefix", id.ID())
		}
	}

	publicIpPrefix := publicipprefixes.PublicIPPrefix{
		Location:         pointer.To(location.Normalize(d.Get("location").(string))),
		ExtendedLocation: expandEdgeZoneModel(d.Get("edge_zone").(string)),
		Sku: &publicipprefixes.PublicIPPrefixSku{
			Name: pointer.ToEnum[publicipprefixes.PublicIPPrefixSkuName](d.Get("sku").(string)),
			Tier: pointer.ToEnum[publicipprefixes.PublicIPPrefixSkuTier](d.Get("sku_tier").(string)),
		},
		Properties: &publicipprefixes.PublicIPPrefixPropertiesFormat{
			PrefixLength:           pointer.To(int64(d.Get("prefix_length").(int))),
			PublicIPAddressVersion: pointer.ToEnum[publicipprefixes.IPVersion](d.Get("ip_version").(string)),
		},
		Tags: tags.Expand(d.Get("tags").(map[string]any)),
	}

	if customIpPrefixId := d.Get("custom_ip_prefix_id").(string); customIpPrefixId != "" {
		publicIpPrefix.Properties.CustomIPPrefix = &publicipprefixes.SubResource{
			Id: pointer.To(customIpPrefixId),
		}
	}

	zones := zones.ExpandUntyped(d.Get("zones").(*schema.Set).List())
	if len(zones) > 0 {
		publicIpPrefix.Zones = &zones
	}

	if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, publicIpPrefix, sdk.SetIDAndIdentityCallback(meta, &id, d)); err != nil {
		return fmt.Errorf("creating %s: %+v", id, err)
	}

	d.SetId(id.ID())
	if err := pluginsdk.SetResourceIdentityData(d, &id); err != nil {
		return err
	}

	return resourcePublicIpPrefixRead(d, meta)
}

func resourcePublicIpPrefixUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := meta.(*clients.Client).Network.PublicIPPrefixes
	ctx, cancel := timeouts.ForUpdate(meta.(*clients.Client).StopContext, d)
	defer cancel()

	id, err := publicipprefixes.ParsePublicIPPrefixID(d.Id())
	if err != nil {
		return err
	}

	if d.HasChange("sku") {
		existing, err := client.Get(ctx, *id, publicipprefixes.DefaultGetOperationOptions())
		if err != nil {
			return fmt.Errorf("retrieving %s: %+v", id, err)
		}
		if existing.Model == nil {
			return fmt.Errorf("retrieving %s: `model` was nil", id)
		}
		if existing.Model.Sku == nil {
			return fmt.Errorf("retrieving %s: `sku` was nil", id)
		}

		existing.Model.Sku.Name = pointer.ToEnum[publicipprefixes.PublicIPPrefixSkuName](d.Get("sku").(string))
		if err := client.CreateOrUpdateThenPoll(ctx, *id, *existing.Model); err != nil {
			return fmt.Errorf("updating %s: %+v", id, err)
		}
	}

	if d.HasChange("tags") {
		payload := publicipprefixes.TagsObject{
			Tags: tags.Expand(d.Get("tags").(map[string]any)),
		}

		if _, err = client.UpdateTags(ctx, *id, payload); err != nil {
			return fmt.Errorf("updating %s: %+v", id, err)
		}
	}

	return resourcePublicIpPrefixRead(d, meta)
}

func resourcePublicIpPrefixRead(d *pluginsdk.ResourceData, meta any) error {
	client := meta.(*clients.Client).Network.PublicIPPrefixes
	ctx, cancel := timeouts.ForRead(meta.(*clients.Client).StopContext, d)
	defer cancel()

	id, err := publicipprefixes.ParsePublicIPPrefixID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id, publicipprefixes.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			d.SetId("")
			return nil
		}

		return fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	d.Set("name", id.PublicIPPrefixName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))
		d.Set("edge_zone", flattenEdgeZoneModel(model.ExtendedLocation))
		d.Set("zones", zones.FlattenUntyped(model.Zones))
		if sku := model.Sku; sku != nil {
			d.Set("sku", pointer.FromEnum(sku.Name))
			d.Set("sku_tier", pointer.FromEnum(sku.Tier))
		}
		if props := model.Properties; props != nil {
			d.Set("prefix_length", props.PrefixLength)
			d.Set("ip_prefix", props.IPPrefix)
			if version := props.PublicIPAddressVersion; version != nil {
				d.Set("ip_version", string(*version))
			}

			customIpPrefixId := ""
			if props.CustomIPPrefix != nil {
				id, err := customipprefixes.ParseCustomIPPrefixID(pointer.From(props.CustomIPPrefix.Id))
				if err != nil {
					return err
				}
				customIpPrefixId = id.ID()
			}
			d.Set("custom_ip_prefix_id", customIpPrefixId)
		}
		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return pluginsdk.SetResourceIdentityData(d, id)
}

func resourcePublicIpPrefixDelete(d *pluginsdk.ResourceData, meta any) error {
	client := meta.(*clients.Client).Network.PublicIPPrefixes
	ctx, cancel := timeouts.ForDelete(meta.(*clients.Client).StopContext, d)
	defer cancel()

	id, err := publicipprefixes.ParsePublicIPPrefixID(d.Id())
	if err != nil {
		return err
	}

	if err := client.DeleteThenPoll(ctx, *id); err != nil {
		return fmt.Errorf("deleting %s: %+v", *id, err)
	}

	return nil
}
