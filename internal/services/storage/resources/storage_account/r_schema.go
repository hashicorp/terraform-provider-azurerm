// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-08-01/storageaccounts"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func storageAccountSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Storage Account. Only lowercase Alphanumeric characters allowed. This must be unique across the entire Azure service, not just within the Resource Group.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.StorageAccountName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"account_kind": {
			Description: "The Kind of account.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     string(storageaccounts.KindStorageVTwo),
			ValidateFunc: validation.StringInSlice([]string{
				string(storageaccounts.KindBlockBlobStorage),
				string(storageaccounts.KindFileStorage),
				string(storageaccounts.KindStorageVTwo),
			}, false),
		},

		"account_tier": {
			Description:  "The Tier to use for this Storage Account. For `BlockBlobStorage` accounts only `Premium` is valid. For `FileStorage` accounts only `Premium` is valid, unless `provisioned_billing_model_version` is set to `V2`, in which case `Standard` is also valid.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForSkuTier(), false),
		},

		"provisioned_billing_model_version": {
			Description: "The version of the **provisioned** billing model (e.g. when `account_kind = \"FileStorage\"` for Storage File).",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			// There are two billing model in Azure Storage (at least for File): Provisioned (V1 or V2) and PAYG.
			// (https://learn.microsoft.com/azure/storage/files/understanding-billing)
			// The version only applies to Provisioned model. When reflecting to the API payload, Provisioned V1 and PAYG
			// look the same, i.e. the `sku.name` will be no suffix for it's first part (e.g. "Standard" in "Standard_LRS").
			// Only for Provisioned V2, there will be a "V2" suffix added, e.g. "StandardV2" in "StandardV2_LRS".
			// Due to this, we don't differentiate the empty string and "V1" here, as they ends up to be an empty suffix.
			//
			// Aside, at least for File, the diff between Provisioned and PYAG is determined by the "account_kind":
			// - account_kind = Storage/StorageV2: PAYG
			// - account_kind = FileStorage: Provisioned
			ValidateFunc: validation.StringInSlice([]string{"V2"}, false),
		},

		"account_replication_type": {
			Description: "The type of replication to use for this Storage Account.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"LRS",
				"ZRS",
				"GRS",
				"RAGRS",
				"GZRS",
				"RAGZRS",
			}, false),
			DiffSuppressFunc: func(_, _, n string, d *schema.ResourceData) bool {
				// Migration of a storage account to/from zonal can take days
				// so the provider doesn't poll and wait for it to complete.
				// While in queue for migration/actively migrating, the Storage Account will return the old `account_replication_type`
				// which we'll suppress here if the configured type matches the target migration type.
				return d.Get("account_replication_type_migration_in_progress").(bool) && n == d.Get("account_replication_type_migrating_to").(string)
			},
		},

		"access_tier": {
			Description: "The access tier for `BlobStorage`, `FileStorage` and `StorageV2` accounts.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// Note: O+C Only valid for FileStorage, BlobStorage & StorageV2 accounts, defaults to "Hot" in create function
			Computed:     true,
			ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForAccessTier(), false), // TODO: docs for `Premium`
		},

		"azure_files_authentication": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"directory_type": {
						Description: "The directory service used.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(storageaccounts.DirectoryServiceOptionsAADDS),
							string(storageaccounts.DirectoryServiceOptionsAADKERB),
							string(storageaccounts.DirectoryServiceOptionsAD),
						}, false),
					},

					"active_directory": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Computed: true, // azignore:AZS007 - pre-existing violation
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"domain_guid": {
									Description:  "The domain GUID.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.IsUUID,
								},

								"domain_name": {
									Description:  "The primary domain that the AD DNS server is authoritative for.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"storage_sid": {
									Description:  "The security identifier (SID) for Azure Storage.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"domain_sid": {
									Description:  "The security identifier (SID).",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"forest_name": {
									Description:  "The Active Directory forest.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"netbios_domain_name": {
									Description:  "The NetBIOS domain name.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
							},
						},
					},

					"default_share_level_permission": {
						Description:  "The default share level permissions applied to all users.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(storageaccounts.DefaultSharePermissionNone),
						ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForDefaultSharePermission(), false),
					},
				},
			},
		},

		"smb_oauth_enabled": {
			Description: "Whether Managed Identities can access SMB Azure file shares using OAuth.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"cross_tenant_replication_enabled": {
			Description: "Whether cross Tenant replication should be enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"custom_domain": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The Custom Domain Name to use for the Storage Account, which will be validated by Azure.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"use_subdomain": {
						Description: "Whether the Custom Domain Name should be validated by using indirect CNAME validation.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
				},
			},
		},

		"customer_managed_key": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key_vault_key_id": {
						Description:  "The ID of the Key Vault Key, supplying a version-less key ID will enable auto-rotation of this key.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeAny, keyvault.NestedItemTypeKey),
					},

					"user_assigned_identity_id": {
						Description:  "The ID of a User Assigned Identity.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: commonids.ValidateUserAssignedIdentityID,
					},
				},
			},
		},

		"edge_zone": commonschema.EdgeZoneOptionalForceNew(),

		"https_traffic_only_enabled": {
			Description: "Boolean flag which forces HTTPS if enabled, see [here](https://learn.microsoft.com/azure/storage/storage-require-secure-transfer/) for more information.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"immutability_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"allow_protected_append_writes": {
						Description: "When enabled, new blocks can be written to an append blob while maintaining immutability protection and compliance. Only new blocks can be added and any existing blocks cannot be modified or deleted.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
					"period_since_creation_in_days": {
						Description: "The immutability period for the blobs in the container since the policy creation, in days.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},
					"state": {
						Description:  "The mode of the policy. `Disabled` state disables the policy, `Unlocked` state allows increase and decrease of immutability retention time and also allows toggling allowProtectedAppendWrites property, `Locked` state only allows the increase of the immutability retention time. A policy can only be created in a Disabled or Unlocked state and can be toggled between the two states. Only a policy in an Unlocked state can transition to a Locked state which cannot be reverted.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForAccountImmutabilityPolicyState(), false),
					},
				},
			},
		},

		"min_tls_version": {
			Description: "The minimum supported TLS version for the Storage Account.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     string(storageaccounts.MinimumTlsVersionTLSOneTwo),
			ValidateFunc: validation.StringInSlice([]string{
				string(storageaccounts.MinimumTlsVersionTLSOneTwo),
			}, false),
		},

		"is_hns_enabled": {
			Description: "Whether Hierarchical Namespace is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"nfsv3_enabled": {
			Description: "Whether NFSv3 protocol is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"allow_nested_items_to_be_public": {
			Description: "Allow or disallow nested items within this Account to opt into being public.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"shared_access_key_enabled": {
			Description: "Whether the Storage Account permits requests to be authorized with the account access key via Shared Key. If false, then all requests, including shared access signatures, must be authorized with Azure Active Directory (Azure AD).",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"public_network_access": {
			Description:  "The public network access setting.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(storageaccounts.PublicNetworkAccessEnabled),
			ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForPublicNetworkAccess(), false),
		},

		"dns_endpoint_type": {
			Description:  "Which DNS endpoint type to use.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(storageaccounts.DnsEndpointTypeStandard),
			ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForDnsEndpointType(), false),
		},

		"default_to_oauth_authentication": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			Default:  false,
		},

		"network_rules": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"bypass": {
						Description: "Whether traffic is bypassed for Logging/Metrics/AzureServices.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						Set:         pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForBypass(), false),
						},
					},

					"ip_rules": {
						Description: "List of public IP or IP ranges in CIDR Format. Only IPv4 addresses are allowed. /31 CIDRs, /32 CIDRs, and Private IP address ranges (as defined in [RFC 1918](https://tools.ietf.org/html/rfc1918#section-3)), are not allowed.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						Set:         pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validate.StorageAccountIpRule,
						},
					},

					"virtual_network_subnet_ids": {
						Description: "A list of resource IDs for subnets.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						Set:         pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"default_action": {
						Description:  "The default action of allow or deny when no other rules match.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForDefaultAction(), false),
					},

					"private_link_access": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"endpoint_resource_id": {
									Description:  "The ID of the Azure resource that should be allowed access to the target Storage Account.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: azure.ValidateResourceID,
								},

								"endpoint_tenant_id": {
									Description:  "The tenant ID of the resource of the resource access rule to be granted access.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Computed:     true, // azignore:AZS007 - pre-existing violation
									ValidateFunc: validation.IsUUID,
								},
							},
						},
					},
				},
			},
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		"blob_properties": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"change_feed_enabled": {
						Description: "Whether the blob service properties for change feed events is enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"change_feed_retention_in_days": {
						Description:  "The duration of change feed events retention in days. Setting this to null (or omit this in the configuration file) indicates an infinite retention of the change feed.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(1, 146000),
					},

					"container_delete_retention_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"days": {
									Description:  "The number of days that the container should be retained, between `1` and `365` days.",
									Type:         pluginsdk.TypeInt,
									Optional:     true,
									Default:      7,
									ValidateFunc: validation.IntBetween(1, 365),
								},
							},
						},
					},

					"cors_rule": SchemaStorageAccountCorsRule(true),

					"default_service_version": {
						Description:  "The API Version which should be used by default for requests to the Data Plane API if an incoming request doesn't specify an API Version.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validate.BlobPropertiesDefaultServiceVersion,
					},

					"delete_retention_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"days": {
									Description:  "The number of days that the blob should be retained, between `1` and `365` days.",
									Type:         pluginsdk.TypeInt,
									Optional:     true,
									Default:      7,
									ValidateFunc: validation.IntBetween(1, 365),
								},
								"permanent_delete_enabled": {
									Description: "Whether permanent deletion of the soft deleted blob versions and snapshots is allowed.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},
							},
						},
					},
					"last_access_time_enabled": {
						Description: "Whether the last access time based tracking is enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"restore_policy": {
						Type:         pluginsdk.TypeList,
						Optional:     true,
						MaxItems:     1,
						RequiredWith: []string{"blob_properties.0.delete_retention_policy"},
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"days": {
									Description:  "The number of days that the blob can be restored, between `1` and `365` days. This must be less than the `days` specified for `delete_retention_policy`.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 365),
								},
							},
						},
					},

					"versioning_enabled": {
						Description: "Whether versioning is enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
				},
			},
		},

		"routing": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"publish_internet_endpoints": {
						Description: "Whether internet routing storage endpoints should be published.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"publish_microsoft_endpoints": {
						Description: "Whether Microsoft routing storage endpoints should be published.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"choice": {
						Description:  "The kind of network routing opted by the user.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(storageaccounts.RoutingChoiceMicrosoftRouting),
						ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForRoutingChoice(), false),
					},
				},
			},
		},

		"share_properties": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cors_rule": SchemaStorageAccountCorsRule(true),

					"retention_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"days": {
									Description:  "The number of days that the `azurerm_storage_share` should be retained, between `1` and `365` days.",
									Type:         pluginsdk.TypeInt,
									Optional:     true,
									Default:      7,
									ValidateFunc: validation.IntBetween(1, 365),
								},
							},
						},
					},

					"smb": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"authentication_types": {
									Description: "A set of SMB authentication methods.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											"Kerberos",
											"NTLMv2",
										}, false),
									},
								},

								"channel_encryption_type": {
									Description: "A set of SMB channel encryption.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											"AES-128-CCM",
											"AES-128-GCM",
											"AES-256-GCM",
										}, false),
									},
								},

								"kerberos_ticket_encryption_type": {
									Description: "A set of Kerberos ticket encryption.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											"AES-256",
											"RC4-HMAC",
										}, false),
									},
								},

								"multichannel_enabled": {
									Description: "Whether multichannel is enabled. This is only supported on Premium Storage Accounts.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"versions": {
									Description: "A set of SMB protocol versions.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											"SMB2.1",
											"SMB3.0",
											"SMB3.1.1",
										}, false),
									},
								},
							},
						},
					},
				},
			},
		},

		"queue_encryption_key_type": {
			Description:  "The encryption type of the queue service.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(storageaccounts.KeyTypeService),
			ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForKeyType(), false),
		},

		"table_encryption_key_type": {
			Description:  "The encryption type of the table service.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(storageaccounts.KeyTypeService),
			ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForKeyType(), false),
		},

		"infrastructure_encryption_enabled": {
			Description: "Whether infrastructure encryption is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"sas_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MinItems: 1,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"expiration_action": {
						Description:  "The SAS expiration action.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(storageaccounts.ExpirationActionLog),
						ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForExpirationAction(), false),
					},
					"expiration_period": {
						Description:  "The SAS expiration period in format of `DD.HH:MM:SS`.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"key_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MinItems: 1,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"expiration_period_in_days": {
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntAtLeast(1),
					},
				},
			},
		},

		"allowed_copy_scope": {
			Description:  "The permitted scope for copy operations between Storage Accounts.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(storageaccounts.PossibleValuesForAllowedCopyScope(), false),
		},

		"sftp_enabled": {
			Description: "Whether to enable SFTP for the Storage Account.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"large_file_share_enabled": {
			Description: "Whether Large File Shares are Enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
		},

		"local_user_enabled": {
			Description: "Whether Local User is Enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"account_replication_type_migration_in_progress": {
			Description: "Whether a replication type migration is in progress.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"account_replication_type_migrating_to": {
			Description: "The `account_replication_type` that the Storage Account is migrating to.",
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

		"tags": {
			Description: "A mapping of tags to assign to the resource.",
			// TODO: introduce/refactor this to use a `commonschema.TagsOptionalWith(a, b, c)` to enable us to handle this in one place
			Type:         pluginsdk.TypeMap,
			Optional:     true,
			ValidateFunc: validate.StorageAccountTags,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},
	}
}
