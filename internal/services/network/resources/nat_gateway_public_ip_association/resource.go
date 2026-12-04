// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package nat_gateway_public_ip_association

//go:generate go run ../../../../tools/generator-tests resourceidentity

import (
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/natgateways"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

const natGatewayPublicIPAssociationResourceName = "azurerm_nat_gateway_public_ip_association"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a NAT Gateway Public IP Address association.",
		Create:      resourceNATGatewayPublicIpAssociationCreate,
		Read:        resourceNATGatewayPublicIpAssociationRead,
		Delete:      resourceNATGatewayPublicIpAssociationDelete,

		Importer: pluginsdk.ImporterValidatingCompositeIdentity(
			commonids.NewCompositeResourceID(&natgateways.NatGatewayId{}, &commonids.PublicIPAddressId{}),
			"nat_gateway_id",
			"public_ip_address_id",
		),

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateCompositeIdentitySchema(
				commonids.NewCompositeResourceID(&natgateways.NatGatewayId{}, &commonids.PublicIPAddressId{}),
				"nat_gateway_id",
				"public_ip_address_id",
			),
		},

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: natGatewayPublicIpAssociationSchema(),
	}
}
