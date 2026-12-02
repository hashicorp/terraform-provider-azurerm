// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet_network_security_group_association

import (
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -parent-id subnet_id

const subnetNetworkSecurityGroupAssociation = "azurerm_subnet_network_security_group_association"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Associates a [Network Security Group](network_security_group.html) with a [Subnet](subnet.html) within a [Virtual Network](virtual_network.html).",
		Create:      resourceSubnetNetworkSecurityGroupAssociationCreate,
		Read:        resourceSubnetNetworkSecurityGroupAssociationRead,
		Delete:      resourceSubnetNetworkSecurityGroupAssociationDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&commonids.SubnetId{}),
		},

		Importer: pluginsdk.ImporterValidatingIdentity(&commonids.SubnetId{}),

		Schema: subnetNetworkSecurityGroupAssociationSchema(),
	}
}
