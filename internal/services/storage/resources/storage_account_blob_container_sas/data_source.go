// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account_blob_container_sas

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/storage"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

const (
	connStringAccountKeyKey  = "AccountKey"
	connStringAccountNameKey = "AccountName"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to obtain a Shared Access Signature (SAS Token) for an existing Storage Account Blob Container.",
		Read:        dataSourceStorageContainerSasRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"connection_string": {
					Description:  "The connection string for the Storage Account to which this SAS applies. Typically directly from the `primary_connection_string` attribute of a terraform created `azurerm_storage_account` resource.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"container_name": {
					Description:  "Name of the container.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"https_only": {
					Description: "Only permit `https` access. If `false`, both `http` and `https` are permitted.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true,
				},

				"ip_address": {
					Description:  "Single IPv4 address or range (connected with a dash) of IPv4 addresses.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validate.SharedAccessSignatureIP,
				},

				"start": {
					Description:  "The starting time and date of validity of this SAS.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.ISO8601DateTime,
				},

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

							"add": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"create": {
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

							"delete_version": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"list": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"tags": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"find": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"move": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"execute": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"ownership": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"permissions": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},

							"set_immutability_policy": {
								Type:     pluginsdk.TypeBool,
								Optional: true,
							},
						},
					},
				},

				"cache_control": {
					Description: "The `Cache-Control` response header that is sent when this SAS token is used.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"content_disposition": {
					Description: "The `Content-Disposition` response header that is sent when this SAS token is used.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"content_encoding": {
					Description: "The `Content-Encoding` response header that is sent when this SAS token is used.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"content_language": {
					Description: "The `Content-Language` response header that is sent when this SAS token is used.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"content_type": {
					Description: "The `Content-Type` response header that is sent when this SAS token is used.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"sas": {
					Description: "The computed Blob Container Shared Access Signature (SAS). The delimiter character (`?`) For the query string is the prefix of `sas`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},
			}
		}),
	}
}

func dataSourceStorageContainerSasRead(d *pluginsdk.ResourceData, _ any) error {
	connString := d.Get("connection_string").(string)
	containerName := d.Get("container_name").(string)
	httpsOnly := d.Get("https_only").(bool)
	ip := d.Get("ip_address").(string)
	start := d.Get("start").(string)
	expiry := d.Get("expiry").(string)
	permissionsIface := d.Get("permissions").([]any)

	// response headers
	cacheControl := d.Get("cache_control").(string)
	contentDisposition := d.Get("content_disposition").(string)
	contentEncoding := d.Get("content_encoding").(string)
	contentLanguage := d.Get("content_language").(string)
	contentType := d.Get("content_type").(string)

	permissions := ""
	if len(permissionsIface) > 0 && permissionsIface[0] != nil {
		permissions = BuildContainerPermissionsString(permissionsIface[0].(map[string]any))
	}

	// Parse the connection string
	kvp, err := storage.ParseAccountSASConnectionString(connString)
	if err != nil {
		return err
	}

	// Create the string to sign with the key...
	accountName := kvp[connStringAccountNameKey]
	accountKey := kvp[connStringAccountKeyKey]
	signedProtocol := "https,http"
	if httpsOnly {
		signedProtocol = "https"
	}
	signedIp := ip
	signedIdentifier := ""
	signedSnapshotTime := ""

	sasToken, err := storage.ComputeContainerSASToken(permissions, start, expiry, accountName, accountKey,
		containerName, signedIdentifier, signedIp, signedProtocol, signedSnapshotTime, cacheControl,
		contentDisposition, contentEncoding, contentLanguage, contentType)
	if err != nil {
		return err
	}

	d.Set("sas", sasToken)
	tokenHash := sha256.Sum256([]byte(sasToken))
	d.SetId(hex.EncodeToString(tokenHash[:]))

	return nil
}

func BuildContainerPermissionsString(perms map[string]any) string {
	orderedPermissions := []struct {
		name   string
		letter string
	}{
		{"read", "r"},
		{"add", "a"},
		{"create", "c"},
		{"write", "w"},
		{"delete", "d"},
		{"delete_version", "x"},
		{"list", "l"},
		{"tags", "t"},
		{"find", "f"},
		{"move", "m"},
		{"execute", "e"},
		{"ownership", "o"},
		{"permissions", "p"},
		{"set_immutability_policy", "i"},
	}

	var retVal strings.Builder

	for _, perm := range orderedPermissions {
		if val, pres := perms[perm.name].(bool); pres && val {
			retVal.WriteString(perm.letter)
		}
	}

	return retVal.String()
}
