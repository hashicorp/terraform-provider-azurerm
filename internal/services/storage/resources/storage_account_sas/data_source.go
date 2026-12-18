// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account_sas

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/hashicorp/go-azure-helpers/storage"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

const (
	connStringAccountKeyKey  = "AccountKey"
	connStringAccountNameKey = "AccountName"
)

// This is an ACCOUNT SAS : https://learn.microsoft.com/rest/api/storageservices/Constructing-an-Account-SAS
// not Service SAS
func RegisterDataSource() *pluginsdk.Resource {
	const sasSignedVersion = "2022-11-02"
	return &pluginsdk.Resource{
		Description: "Use this data source to obtain a Shared Access Signature (SAS Token) for an existing Storage Account.",
		Read:        dataSourceStorageAccountSasRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"connection_string": {
					Description: "The connection string for the Storage Account to which this SAS applies. Typically directly from the `primary_connection_string` attribute of a terraform created `azurerm_storage_account` resource.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					Sensitive:   true,
				},

				"https_only": {
					Description: "Only permit `https` access. If `false`, both `http` and `https` are permitted.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true,
				},

				"ip_addresses": {
					Description: "IP address, or a range of IP addresses, from which to accept requests. When specifying a range, the range is inclusive.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.Any(
						validation.IsIPv4Address,
						validation.IsIPv4Range,
					),
				},

				"signed_version": {
					Description: "The signed storage service version to use to authorize requests made with this account SAS.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Default:     sasSignedVersion,
				},

				"resource_types": {
					Type:     pluginsdk.TypeList,
					Required: true,
					MaxItems: 1,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"service": {
								Type:     pluginsdk.TypeBool,
								Required: true,
							},

							"container": {
								Type:     pluginsdk.TypeBool,
								Required: true,
							},

							"object": {
								Type:     pluginsdk.TypeBool,
								Required: true,
							},
						},
					},
				},

				"services": {
					Type:     pluginsdk.TypeList,
					Required: true,
					MaxItems: 1,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"blob": {
								Type:     pluginsdk.TypeBool,
								Required: true,
							},

							"queue": {
								Type:     pluginsdk.TypeBool,
								Required: true,
							},

							"table": {
								Type:     pluginsdk.TypeBool,
								Required: true,
							},

							"file": {
								Type:     pluginsdk.TypeBool,
								Required: true,
							},
						},
					},
				},

				// Always in UTC and must be ISO-8601 format
				"start": {
					Description:  "The starting time and date of validity of this SAS.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.ISO8601DateTime,
				},

				// Always in UTC and must be ISO-8601 format
				"expiry": {
					Description:  "The expiration time and date of this SAS.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.ISO8601DateTime,
				},

				"permissions": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"read": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"write": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"delete": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"list": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"add": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"create": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"update": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"process": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"tag": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"filter": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},
						},
					},
				},

				"sas": {
					Description: "The computed Account Shared Access Signature (SAS).",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},
			}
		}),
	}
}

func dataSourceStorageAccountSasRead(d *pluginsdk.ResourceData, _ any) error {
	connString := d.Get("connection_string").(string)
	httpsOnly := d.Get("https_only").(bool)
	ipAddresses := d.Get("ip_addresses").(string)
	signedVersion := d.Get("signed_version").(string)
	resourceTypesIface := d.Get("resource_types").([]any)
	servicesIface := d.Get("services").([]any)
	start := d.Get("start").(string)
	expiry := d.Get("expiry").(string)
	permissionsIface := d.Get("permissions").([]any)

	resourceTypes := BuildResourceTypesString(resourceTypesIface[0].(map[string]any))
	services := BuildServicesString(servicesIface[0].(map[string]any))

	permissions := ""
	if len(permissionsIface) > 0 && permissionsIface[0] != nil {
		permissions = BuildPermissionsString(permissionsIface[0].(map[string]any))
	}

	// Parse the connection string
	kvp, err := storage.ParseAccountSASConnectionString(connString)
	if err != nil {
		return err
	}

	// Create the string to sign with the key...

	// Details on how to do this are here:
	// https://learn.microsoft.com/rest/api/storageservices/Constructing-an-Account-SAS
	accountName := kvp[connStringAccountNameKey]
	accountKey := kvp[connStringAccountKeyKey]
	signedProtocol := "https,http"
	if httpsOnly {
		signedProtocol = "https"
	}

	// TODO: implement support for signedEncryptionScope
	signedEncryptionScope := ""

	sasToken, err := storage.ComputeAccountSASToken(accountName, accountKey, permissions, services, resourceTypes,
		start, expiry, signedProtocol, ipAddresses, signedVersion, signedEncryptionScope)
	if err != nil {
		return err
	}

	d.Set("sas", sasToken)
	tokenHash := sha256.Sum256([]byte(sasToken))
	d.SetId(hex.EncodeToString(tokenHash[:]))

	return nil
}

func BuildPermissionsString(perms map[string]any) string {
	retVal := ""

	if val, pres := perms["read"].(bool); pres && val {
		retVal += "r"
	}

	if val, pres := perms["write"].(bool); pres && val {
		retVal += "w"
	}

	if val, pres := perms["delete"].(bool); pres && val {
		retVal += "d"
	}

	if val, pres := perms["list"].(bool); pres && val {
		retVal += "l"
	}

	if val, pres := perms["add"].(bool); pres && val {
		retVal += "a"
	}

	if val, pres := perms["create"].(bool); pres && val {
		retVal += "c"
	}

	if val, pres := perms["update"].(bool); pres && val {
		retVal += "u"
	}

	if val, pres := perms["process"].(bool); pres && val {
		retVal += "p"
	}

	if val, pres := perms["tag"].(bool); pres && val {
		retVal += "t"
	}

	if val, pres := perms["filter"].(bool); pres && val {
		retVal += "f"
	}

	return retVal
}

func BuildServicesString(services map[string]any) string {
	retVal := ""

	if val, pres := services["blob"].(bool); pres && val {
		retVal += "b"
	}

	if val, pres := services["queue"].(bool); pres && val {
		retVal += "q"
	}

	if val, pres := services["table"].(bool); pres && val {
		retVal += "t"
	}

	if val, pres := services["file"].(bool); pres && val {
		retVal += "f"
	}

	return retVal
}

func BuildResourceTypesString(resTypes map[string]any) string {
	retVal := ""

	if val, pres := resTypes["service"].(bool); pres && val {
		retVal += "s"
	}

	if val, pres := resTypes["container"].(bool); pres && val {
		retVal += "c"
	}

	if val, pres := resTypes["object"].(bool); pres && val {
		retVal += "o"
	}

	return retVal
}
