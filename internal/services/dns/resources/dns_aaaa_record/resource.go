// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dns_aaaa_record

import (
	"errors"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/dns/2018-05-01/recordsets"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/dns/resources/dns_aaaa_record/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Enables you to manage DNS AAAA Records within Azure DNS.",
		Create:      resourceDnsAaaaRecordCreateUpdate,
		Read:        resourceDnsAaaaRecordRead,
		Update:      resourceDnsAaaaRecordCreateUpdate,
		Delete:      resourceDnsAaaaRecordDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			parsed, err := recordsets.ParseRecordTypeID(id)
			if err != nil {
				return err
			}
			if parsed.RecordType != recordsets.RecordTypeAAAA {
				return errors.New("this resource only supports 'AAAA' records")
			}
			return nil
		}),

		SchemaVersion: 1,
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.AAAARecordV0ToV1{},
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(dnsAaaaRecordSchema),
	}
}
