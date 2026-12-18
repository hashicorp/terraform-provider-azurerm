// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_server_transparent_data_encryption

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/resources/mssql_server_transparent_data_encryption/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages the transparent data encryption configuration for an MSSQL Server.",
		Create:      resourceMsSqlTransparentDataEncryptionCreateUpdate,
		Read:        resourceMsSqlTransparentDataEncryptionRead,
		Update:      resourceMsSqlTransparentDataEncryptionCreateUpdate,
		Delete:      resourceMsSqlTransparentDataEncryptionDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.EncryptionProtectorID(id)

			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaVersion: 1,
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.MsSqlTransparentDataEncryptionV0ToV1{},
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(mssqlServerTransparentDataEncryptionSchema),
	}
}
