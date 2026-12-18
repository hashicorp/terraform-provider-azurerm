// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventhub_namespace

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/eventhub/2026-01-01/ehnamespaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/eventhub/2026-01-01/networkrulesets"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	eventhubclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/eventhub/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceEventHubNamespaceUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := eventhubclient.From(meta).NamespacesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreateUpdate(meta, d)
	defer cancel()

	id := ehnamespaces.NewNamespaceID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	locks.ByName(id.NamespaceName, eventHubNamespaceResourceName)
	defer locks.UnlockByName(id.NamespaceName, eventHubNamespaceResourceName)

	location := location.Normalize(d.Get("location").(string))
	sku := d.Get("sku").(string)
	capacity := int32(d.Get("capacity").(int))
	t := d.Get("tags").(map[string]any)
	autoInflateEnabled := d.Get("auto_inflate_enabled").(bool)

	publicNetworkEnabled := ehnamespaces.PublicNetworkAccessEnabled
	if !d.Get("public_network_access_enabled").(bool) {
		publicNetworkEnabled = ehnamespaces.PublicNetworkAccessDisabled
	}

	disableLocalAuth := !d.Get("local_authentication_enabled").(bool)

	identity, err := identity.ExpandSystemAndUserAssignedMap(d.Get("identity").([]any))
	if err != nil {
		return fmt.Errorf("expanding `identity`: %+v", err)
	}

	parameters := ehnamespaces.EHNamespace{
		Location: &location,
		Sku: &ehnamespaces.Sku{
			Name: ehnamespaces.SkuName(sku),
			Tier: func() *ehnamespaces.SkuTier {
				return pointer.ToEnum[ehnamespaces.SkuTier](sku)
			}(),
			Capacity: pointer.To(int64(capacity)),
		},
		Identity: identity,
		Properties: &ehnamespaces.EHNamespaceProperties{
			IsAutoInflateEnabled: pointer.To(autoInflateEnabled),
			DisableLocalAuth:     pointer.To(disableLocalAuth),
			PublicNetworkAccess:  &publicNetworkEnabled,
		},
		Tags: tags.Expand(t),
	}

	if v := d.Get("dedicated_cluster_id").(string); v != "" {
		parameters.Properties.ClusterArmId = pointer.To(v)
	}

	if tlsValue := d.Get("minimum_tls_version").(string); tlsValue != "" {
		parameters.Properties.MinimumTlsVersion = pointer.ToEnum[ehnamespaces.TlsVersion](tlsValue)
	}

	if d.HasChange("maximum_throughput_units") {
		parameters.Properties.MaximumThroughputUnits = pointer.To(int64(d.Get("maximum_throughput_units").(int)))
	}

	if d.HasChange("geo_replication") {
		oldGeoReplication, newGeoReplication := d.GetChange("geo_replication")
		parameters.Properties.GeoDataReplication = expandEventHubNamespaceGeoReplication(newGeoReplication.([]any))
		if parameters.Properties.GeoDataReplication == nil {
			parameters.Properties.GeoDataReplication = eventHubNamespaceGeoReplicationPrimaryOnly(oldGeoReplication.([]any), location)
		}
	}

	// @favoretti: if we are downgrading from Standard to Basic SKU and namespace had both autoInflate enabled and
	// maximumThroughputUnits set - we need to force throughput units back to 0, otherwise downgrade fails
	//
	// See: https://github.com/hashicorp/terraform-provider-azurerm/issues/10244
	//
	if *parameters.Sku.Tier == ehnamespaces.SkuTierBasic && !autoInflateEnabled {
		parameters.Properties.MaximumThroughputUnits = pointer.To(int64(0))
	}

	if _, err = client.NamespacesUpdate(ctx, id, parameters); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	deadline, _ := ctx.Deadline()
	stateConf := &pluginsdk.StateChangeConf{
		Pending:      []string{"Activating", "ActivatingIdentity", "Updating", "Pending"},
		Target:       []string{"Succeeded"},
		Refresh:      eventHubNamespaceProvisioningStateRefreshFunc(ctx, client, id),
		Timeout:      time.Until(deadline),
		PollInterval: 10 * time.Second,
	}

	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("waiting for %s to be updated: %+v", id, err)
	}

	if d.HasChange("network_rulesets") {
		// cannot use network rulesets with the basic SKU
		if parameters.Sku.Name == ehnamespaces.SkuNameBasic {
			return errors.New("network_rulesets cannot be used when the SKU is basic")
		}

		ruleSets := d.Get("network_rulesets")
		ruleSetProperties, err := expandEventHubNamespaceNetworkRuleset(ruleSets.([]any))
		if err != nil {
			return err
		}
		rulesets := networkrulesets.NetworkRuleSet{
			Properties: ruleSetProperties,
		}

		if !strings.EqualFold(string(*rulesets.Properties.PublicNetworkAccess), string(*parameters.Properties.PublicNetworkAccess)) {
			return errors.New("the value of public network access of namespace should be the same as of the network rulesets")
		}

		ruleSetsClient := eventhubclient.From(meta).NetworkRuleSetsClient
		namespaceId := networkrulesets.NewNamespaceID(id.SubscriptionId, id.ResourceGroupName, id.NamespaceName)
		if _, err := ruleSetsClient.NamespacesCreateOrUpdateNetworkRuleSet(ctx, namespaceId, rulesets); err != nil {
			return fmt.Errorf("setting network ruleset properties for %s: %+v", id, err)
		}
	}

	return resourceEventHubNamespaceRead(d, meta)
}

func eventHubNamespaceGeoReplicationPrimaryOnly(previous []any, namespaceLocation string) *ehnamespaces.GeoDataReplicationProperties {
	primaryLocation := namespaceLocation
	if existing := expandEventHubNamespaceGeoReplication(previous); existing != nil {
		for _, replica := range pointer.From(existing.Locations) {
			if pointer.From(replica.RoleType) == ehnamespaces.GeoDRRoleTypePrimary {
				primaryLocation = pointer.From(replica.LocationName)
			}
		}
	}

	return &ehnamespaces.GeoDataReplicationProperties{
		Locations: &[]ehnamespaces.NamespaceReplicaLocation{
			{
				LocationName: pointer.To(primaryLocation),
				RoleType:     pointer.To(ehnamespaces.GeoDRRoleTypePrimary),
			},
		},
	}
}
