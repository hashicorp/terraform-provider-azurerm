// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kusto_cluster

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/kusto/2024-04-13/clusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/kusto/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func kustoClusterSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Kusto Cluster to create. Only lowercase Alphanumeric characters allowed, starting with a letter.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.ClusterName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		"sku": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the SKU.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						// the API spec is missing these SKUs, see https://github.com/Azure/azure-rest-api-specs/issues/49057
						ValidateFunc: validation.StringInSlice(append(clusters.PossibleValuesForAzureSkuName(),
							"Standard_D16ads_v6",
							"Standard_D16ds_v6",
							"Standard_D2ads_v6",
							"Standard_D2ds_v6",
							"Standard_D32ads_v6",
							"Standard_D32ds_v6",
							"Standard_D4ads_v6",
							"Standard_D4ds_v6",
							"Standard_D8ads_v6",
							"Standard_D8ds_v6",
							"Standard_E16ads_v6",
							"Standard_E16as_v6+3TB_PS",
							"Standard_E16as_v6+4TB_PS",
							"Standard_E16s_v6+3TB_PS",
							"Standard_E16s_v6+4TB_PS",
							"Standard_E2ads_v6",
							"Standard_E32a_v4",
							"Standard_E32ads_v5",
							"Standard_E32ads_v6",
							"Standard_E32as_v4+4TB_PS",
							"Standard_E32d_v4",
							"Standard_E32s_v4+4TB_PS",
							"Standard_E32s_v5+4TB_PS",
							"Standard_E4ads_v6",
							"Standard_E80ids_v4+32TB_PS",
							"Standard_E8ads_v6",
							"Standard_E8as_v6+1TB_PS",
							"Standard_E8as_v6+2TB_PS",
							"Standard_E8s_v6+1TB_PS",
							"Standard_E8s_v6+2TB_PS",
							"Standard_EC8ads_v6",
							"Standard_L16aos_v4",
							"Standard_L16as_v4",
							"Standard_L16as_v5",
							"Standard_L16s_v4",
							"Standard_L32aos_v4",
							"Standard_L32as_v4",
							"Standard_L32as_v5",
							"Standard_L32s_v4",
							"Standard_L8aos_v4",
							"Standard_L8as_v4",
							"Standard_L8as_v5",
							"Standard_L8s_v4",
						), false),
					},

					"capacity": {
						Description:  "The node count for the cluster. Boundaries depend on the SKU name.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.IntBetween(1, 1000),
					},
				},
			},
		},

		"allowed_fqdns": {
			Description: "List of allowed FQDNs (Fully Qualified Domain Name) for egress from Cluster.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"allowed_ip_ranges": {
			Description: "The list of IPs in the format of CIDR allowed to connect to the cluster.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"trusted_external_tenants": {
			Description: "A list of tenant IDs that are trusted by the cluster. Use `trusted_external_tenants = [\"*\"]` to explicitly allow all other tenants, `trusted_external_tenants = [\"MyTenantOnly\"]` for only your tenant or `trusted_external_tenants = [\"<tenantId1>\", \"<tenantIdx>\"]` to allow specific other tenants.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ConfigMode:  pluginsdk.SchemaConfigModeAttr,
			// TODO: Remove this temporary workaround once a global fix for perpetual TypeList order diffs is available.
			// The Azure Data Explorer API returns tenants in its own order, so compare sorted tenant lists.
			DiffSuppressFunc: diffSuppressTrustedExternalTenants,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.Any(validation.IsUUID, validation.StringIsEmpty, validation.StringInSlice([]string{"*"}, false)),
			},
		},

		"optimized_auto_scale": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"minimum_instances": {
						Description:  "The minimum number of allowed instances.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(0, 1000),
					},
					"maximum_instances": {
						Description:  "The maximum number of allowed instances.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(0, 1000),
					},
				},
			},
		},

		"uri": {
			Description: "The FQDN of the Azure Kusto Cluster.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"data_ingestion_uri": {
			Description: "The Kusto Cluster URI to be used for data ingestion.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"language_extension": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of the language extension.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(clusters.PossibleValuesForLanguageExtensionName(), false),
					},
					"image": {
						Description:  "The language extension image.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(clusters.PossibleValuesForLanguageExtensionImageName(), false),
					},
				},
			},
		},

		"public_ip_type": {
			Description:  "What public IP type to create - IPv4 (default), or DualStack (both IPv4 and IPv6).",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(clusters.PublicIPTypeIPvFour),
			ValidateFunc: validation.StringInSlice(clusters.PossibleValuesForPublicIPType(), false),
		},

		"public_network_access_enabled": {
			Description: "Whether the public network access is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"outbound_network_access_restricted": {
			Description: "Whether to restrict outbound network access.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"double_encryption_enabled": {
			Description: "Whether the cluster's double encryption is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
		},

		"auto_stop_enabled": {
			Description: "Whether the cluster could be automatically stopped (due to lack of data or no activity for many days).",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"disk_encryption_enabled": {
			Description: "Whether the cluster's disks are encrypted.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"streaming_ingestion_enabled": {
			Description: "Whether the streaming ingest is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"purge_enabled": {
			Description: "Whether the purge operations are enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"zones": commonschema.ZonesMultipleOptionalForceNew(),

		"tags": commonschema.Tags(),
	}
}
