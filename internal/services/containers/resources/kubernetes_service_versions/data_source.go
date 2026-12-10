// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_service_versions

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2019-08-01/containerservices"
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to retrieve the version of Kubernetes supported by Azure Kubernetes Service.",
		Read:        dataSourceKubernetesServiceVersionsRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"location": commonschema.Location(),

				"version_prefix": {
					Description: "A prefix filter for the versions of Kubernetes which should be returned; for example `1.` will return `1.9` to `1.14`, whereas `1.12` will return `1.12.2`.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"versions": {
					Description: "The list of all supported versions.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"latest_version": {
					Description: "The most recent version available. If `include_preview == false`, this is the most recent non-preview version available.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"default_version": {
					Description: "The N-1 minor non-preview version and latest patch.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"include_preview": {
					Description: "Whether Preview versions of Kubernetes in AKS should be included.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true,
				},
			}
		}),
	}
}

func dataSourceKubernetesServiceVersionsRead(d *pluginsdk.ResourceData, meta any) error {
	client := containersclient.From(meta).ServicesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := containerservices.NewLocationID(subscriptionId, location.Normalize(d.Get("location").(string)))
	options := containerservices.DefaultListOrchestratorsOperationOptions()
	options.ResourceType = pointer.To("managedClusters")
	listResp, err := client.ListOrchestrators(ctx, id, options)
	if err != nil {
		if response.WasNotFound(listResp.HttpResponse) {
			return fmt.Errorf("no Kubernetes Service versions found for location %q", id.LocationName)
		}
		return fmt.Errorf("retrieving Kubernetes Versions in %q: %+v", id.LocationName, err)
	}

	lv, err := version.NewVersion("0.0.0")
	if err != nil {
		return fmt.Errorf("cannot set version baseline (likely an issue in go-version): %+v", err)
	}
	dv, err := version.NewVersion("0.0.0")
	if err != nil {
		return fmt.Errorf("cannot set default version baseline (likely an issue in go-version): %+v", err)
	}

	var versions []string
	versionPrefix := d.Get("version_prefix").(string)
	includePreview := d.Get("include_preview").(bool)

	if model := listResp.Model; model != nil {
		for _, rawV := range model.Properties.Orchestrators {
			isPreview := false
			isDefault := false
			orchestratorType := rawV.OrchestratorType
			kubeVersion := rawV.OrchestratorVersion

			if rawV.IsPreview == nil {
				log.Printf("[DEBUG] IsPreview is nil")
			} else {
				isPreview = *rawV.IsPreview
				log.Printf("[DEBUG] IsPreview is %t", isPreview)
			}

			if !strings.EqualFold(orchestratorType, "Kubernetes") {
				log.Printf("[DEBUG] Orchestrator %q was not Kubernetes", orchestratorType)
				continue
			}

			if versionPrefix != "" && !strings.HasPrefix(kubeVersion, versionPrefix) {
				log.Printf("[DEBUG] Version %q doesn't match the prefix %q", kubeVersion, versionPrefix)
				continue
			}

			if isPreview && !includePreview {
				log.Printf("[DEBUG] Orchestrator %q is a preview release, ignoring", kubeVersion)
				continue
			}

			versions = append(versions, kubeVersion)
			v, err := version.NewVersion(kubeVersion)
			if err != nil {
				log.Printf("[WARN] Cannot parse orchestrator version %q - skipping: %s", kubeVersion, err)
				continue
			}

			if v.GreaterThan(lv) {
				lv = v
			}

			if rawV.Default != nil {
				isDefault = *rawV.Default
				log.Printf("[DEBUG] Default is %t", isDefault)
			}

			if isDefault && v.GreaterThan(dv) {
				dv = v
			}
		}
	}

	d.SetId(id.ID())
	d.Set("versions", versions)
	d.Set("latest_version", lv.Original())
	d.Set("default_version", dv.Original())

	return nil
}
