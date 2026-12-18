// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-08-01/storageaccounts"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Storage Account.",
		Read:        dataSourceStorageAccountRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Storage Account.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.StorageAccountName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"account_kind": {
					Description: "The Kind of account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"account_tier": {
					Description: "The Tier of this Storage Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"account_replication_type": {
					Description: "The type of replication used for this Storage Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"access_tier": {
					Description: "The access tier for `BlobStorage` accounts.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"custom_domain": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"https_traffic_only_enabled": {
					Description: "Whether traffic is only allowed via HTTPS. See [here](https://learn.microsoft.com/azure/storage/storage-require-secure-transfer/) for more information.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"min_tls_version": {
					Description: "The minimum supported TLS version for this Storage Account.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"allow_nested_items_to_be_public": {
					Description: "Whether nested items in the Storage Account are publicly accessible.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"is_hns_enabled": {
					Description: "Whether Hierarchical Namespace is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"nfsv3_enabled": {
					Description: "Whether NFSv3 protocol is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"public_network_access": {
					Description: "The public network access setting of the Storage Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_location": {
					Description: "The primary location of the Storage Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_location": {
					Description: "The secondary location of the Storage Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_blob_endpoint": {
					Description: "The endpoint URL for blob storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_blob_host": {
					Description: "The hostname with port if applicable for blob storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_blob_internet_endpoint": {
					Description: "The internet routing endpoint URL for blob storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_blob_internet_host": {
					Description: "The internet routing hostname with port if applicable for blob storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_blob_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for blob storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_blob_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for blob storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_blob_endpoint": {
					Description: "The endpoint URL for blob storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_blob_host": {
					Description: "The hostname with port if applicable for blob storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_blob_internet_endpoint": {
					Description: "The internet routing endpoint URL for blob storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_blob_internet_host": {
					Description: "The internet routing hostname with port if applicable for blob storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_blob_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for blob storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_blob_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for blob storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_queue_endpoint": {
					Description: "The endpoint URL for queue storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_queue_host": {
					Description: "The hostname with port if applicable for queue storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_queue_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for queue storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_queue_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for queue storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_queue_endpoint": {
					Description: "The endpoint URL for queue storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_queue_host": {
					Description: "The hostname with port if applicable for queue storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_queue_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for queue storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_queue_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for queue storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_table_endpoint": {
					Description: "The endpoint URL for table storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_table_host": {
					Description: "The hostname with port if applicable for table storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_table_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for table storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_table_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for table storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_table_endpoint": {
					Description: "The endpoint URL for table storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_table_host": {
					Description: "The hostname with port if applicable for table storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_table_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for table storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_table_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for table storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_web_endpoint": {
					Description: "The endpoint URL for web storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_web_host": {
					Description: "The hostname with port if applicable for web storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_web_internet_endpoint": {
					Description: "The internet routing endpoint URL for web storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_web_internet_host": {
					Description: "The internet routing hostname with port if applicable for web storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_web_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for web storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_web_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for web storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_web_endpoint": {
					Description: "The endpoint URL for web storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_web_host": {
					Description: "The hostname with port if applicable for web storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_web_internet_endpoint": {
					Description: "The internet routing endpoint URL for web storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_web_internet_host": {
					Description: "The internet routing hostname with port if applicable for web storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_web_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for web storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_web_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for web storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_dfs_endpoint": {
					Description: "The endpoint URL for DFS storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_dfs_host": {
					Description: "The hostname with port if applicable for DFS storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_dfs_internet_endpoint": {
					Description: "The internet routing endpoint URL for DFS storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_dfs_internet_host": {
					Description: "The internet routing hostname with port if applicable for DFS storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_dfs_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for DFS storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_dfs_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for DFS storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_dfs_endpoint": {
					Description: "The endpoint URL for DFS storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_dfs_host": {
					Description: "The hostname with port if applicable for DFS storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_dfs_internet_endpoint": {
					Description: "The internet routing endpoint URL for DFS storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_dfs_internet_host": {
					Description: "The internet routing hostname with port if applicable for DFS storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_dfs_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for DFS storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_dfs_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for DFS storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_file_endpoint": {
					Description: "The endpoint URL for file storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_file_host": {
					Description: "The hostname with port if applicable for file storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_file_internet_endpoint": {
					Description: "The internet routing endpoint URL for file storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_file_internet_host": {
					Description: "The internet routing hostname with port if applicable for file storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_file_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for file storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_file_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for file storage in the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_file_endpoint": {
					Description: "The endpoint URL for file storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_file_host": {
					Description: "The hostname with port if applicable for file storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_file_internet_host": {
					Description: "The internet routing hostname with port if applicable for file storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_file_internet_endpoint": {
					Description: "The internet routing endpoint URL for file storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_file_microsoft_host": {
					Description: "The microsoft routing hostname with port if applicable for file storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_file_microsoft_endpoint": {
					Description: "The microsoft routing endpoint URL for file storage in the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_access_key": {
					Description: "The primary access key for the Storage Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_access_key": {
					Description: "The secondary access key for the Storage Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"primary_connection_string": {
					Description: "The connection string associated with the primary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_connection_string": {
					Description: "The connection string associated with the secondary location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"primary_blob_connection_string": {
					Description: "The connection string associated with the primary blob location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_blob_connection_string": {
					Description: "The connection string associated with the secondary blob location.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"queue_encryption_key_type": {
					Description: "The encryption key type of the queue.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"table_encryption_key_type": {
					Description: "The encryption key type of the table.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"infrastructure_encryption_enabled": {
					Description: "Whether infrastructure encryption is enabled. See [here](https://learn.microsoft.com/azure/storage/common/infrastructure-encryption-enable/) for more information.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"azure_files_authentication": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"directory_type": {
								Description: "The directory service used for this Storage Account.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"active_directory": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"domain_name": {
											Description: "The primary domain that the AD DNS server is authoritative for.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"netbios_domain_name": {
											Description: "The NetBIOS domain name.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"forest_name": {
											Description: "The name of the Active Directory forest.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"domain_guid": {
											Description: "The domain GUID.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"domain_sid": {
											Description: "The domain security identifier.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"storage_sid": {
											Description: "The security identifier for Azure Storage.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},
							"default_share_level_permission": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"smb_oauth_enabled": {
					Description: "Whether Managed Identities can access SMB Azure file shares using OAuth.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"dns_endpoint_type": {
					Description: "Which DNS endpoint type is used.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceStorageAccountRead(d *pluginsdk.ResourceData, meta any) error {
	client := storageclient.From(meta).ResourceManager.StorageAccounts
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	storageDomainSuffix, ok := account.From(meta).Environment.Storage.DomainSuffix()
	if !ok {
		return fmt.Errorf("could not determine Storage domain suffix for environment %q", account.From(meta).Environment.Name)
	}

	id := commonids.NewStorageAccountID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.GetProperties(ctx, id, storageaccounts.DefaultGetPropertiesOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	listKeysOpts := storageaccounts.DefaultListKeysOperationOptions()
	listKeysOpts.Expand = pointer.To(storageaccounts.ExpandKerb)
	keys, err := client.ListKeys(ctx, id, listKeysOpts)
	if err != nil {
		hasWriteLock := response.WasConflict(keys.HttpResponse)
		doesntHavePermissions := response.WasForbidden(keys.HttpResponse) || response.WasStatusCode(keys.HttpResponse, http.StatusUnauthorized)
		if !hasWriteLock && !doesntHavePermissions {
			return fmt.Errorf("listing Keys for %s: %+v", id, err)
		}
	}

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))
		d.Set("account_kind", pointer.FromEnum(model.Kind))

		// NOTE: we should expose EdgeZone in the future

		if sku := model.Sku; sku != nil {
			d.Set("account_tier", pointer.From(sku.Tier))
			d.Set("account_replication_type", strings.Split(string(sku.Name), "_")[1])
		}

		flattenedIdentity, err := identity.FlattenLegacySystemAndUserAssignedMap(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err := d.Set("identity", flattenedIdentity); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}

		if props := model.Properties; props != nil {
			d.Set("access_tier", pointer.From(props.AccessTier))
			d.Set("allow_nested_items_to_be_public", pointer.From(props.AllowBlobPublicAccess))
			if err := d.Set("custom_domain", flattenAccountCustomDomain(props.CustomDomain)); err != nil {
				return fmt.Errorf("setting `custom_domain`: %+v", err)
			}
			d.Set("https_traffic_only_enabled", pointer.From(props.SupportsHTTPSTrafficOnly))
			d.Set("is_hns_enabled", pointer.From(props.IsHnsEnabled))
			d.Set("nfsv3_enabled", pointer.From(props.IsNfsV3Enabled))
			d.Set("primary_location", location.NormalizeNilable(props.PrimaryLocation))
			d.Set("secondary_location", location.NormalizeNilable(props.SecondaryLocation))
			d.Set("public_network_access", pointer.FromEnum(props.PublicNetworkAccess))

			// Setting the encryption key type to "Service" in PUT. The following GET will not return the queue/table in the service list of its response.
			// So defaults to setting the encryption key type to "Service" if it is absent in the GET response. Also, define the default value as "Service" in the schema.
			infrastructureEncryption := false
			queueEncryptionKeyType := string(storageaccounts.KeyTypeService)
			tableEncryptionKeyType := string(storageaccounts.KeyTypeService)
			if encryption := props.Encryption; encryption != nil {
				infrastructureEncryption = pointer.From(encryption.RequireInfrastructureEncryption)

				if encryption.Services != nil {
					if encryption.Services.Queue != nil && encryption.Services.Queue.KeyType != nil {
						queueEncryptionKeyType = string(*encryption.Services.Queue.KeyType)
					}
					if encryption.Services.Table != nil && encryption.Services.Table.KeyType != nil {
						tableEncryptionKeyType = string(*encryption.Services.Table.KeyType)
					}
				}
			}
			d.Set("infrastructure_encryption_enabled", infrastructureEncryption)
			d.Set("queue_encryption_key_type", queueEncryptionKeyType)
			d.Set("table_encryption_key_type", tableEncryptionKeyType)

			// For storage account created using old API, the response of GET call will not return "min_tls_version"
			minTlsVersion := string(storageaccounts.MinimumTlsVersionTLSOneZero)
			if props.MinimumTlsVersion != nil {
				minTlsVersion = string(*props.MinimumTlsVersion)
			}
			d.Set("min_tls_version", minTlsVersion)

			// DNSEndpointType is null when unconfigured - therefore default this to Standard
			dnsEndpointType := storageaccounts.DnsEndpointTypeStandard
			if props.DnsEndpointType != nil {
				dnsEndpointType = *props.DnsEndpointType
			}
			d.Set("dns_endpoint_type", string(dnsEndpointType))

			if err := d.Set("azure_files_authentication", flattenAccountAzureFilesAuthentication(props.AzureFilesIdentityBasedAuthentication)); err != nil {
				return fmt.Errorf("setting `azure_files_authentication`: %+v", err)
			}
			smbOAuthEnabled := false
			if afa := props.AzureFilesIdentityBasedAuthentication; afa != nil && afa.SmbOAuthSettings != nil {
				smbOAuthEnabled = pointer.From(afa.SmbOAuthSettings.IsSmbOAuthEnabled)
			}
			d.Set("smb_oauth_enabled", smbOAuthEnabled)
		}
	}

	var primaryEndpoints *storageaccounts.Endpoints
	var secondaryEndpoints *storageaccounts.Endpoints
	var routingPreference *storageaccounts.RoutingPreference
	if model := resp.Model; model != nil && model.Properties != nil {
		primaryEndpoints = model.Properties.PrimaryEndpoints
		routingPreference = model.Properties.RoutingPreference
		secondaryEndpoints = model.Properties.SecondaryEndpoints
	}
	endpoints := flattenAccountEndpoints(primaryEndpoints, secondaryEndpoints, routingPreference)
	endpoints.set(d)

	storageAccountKeys := make([]storageaccounts.StorageAccountKey, 0)
	if keys.Model != nil && keys.Model.Keys != nil {
		storageAccountKeys = *keys.Model.Keys
	}
	keysAndConnectionStrings := flattenAccountAccessKeysAndConnectionStrings(id.StorageAccountName, *storageDomainSuffix, storageAccountKeys, endpoints)
	keysAndConnectionStrings.set(d)

	return nil
}
