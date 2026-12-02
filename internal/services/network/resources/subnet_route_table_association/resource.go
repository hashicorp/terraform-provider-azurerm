// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet_route_table_association

import (
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -parent-id subnet_id

const subnetRouteTableAssociation = "azurerm_subnet_route_table_association"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Associates a [Route Table](route_table.html) with a [Subnet](subnet.html) within a [Virtual Network](virtual_network.html).",
		Create:      resourceSubnetRouteTableAssociationCreate,
		Read:        resourceSubnetRouteTableAssociationRead,
		Delete:      resourceSubnetRouteTableAssociationDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&commonids.SubnetId{}),
		},

		Importer: pluginsdk.ImporterValidatingIdentity(&commonids.SubnetId{}),

		Schema: subnetRouteTableAssociationSchema(),
	}
}
