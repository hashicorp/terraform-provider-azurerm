// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package workloads_sap_three_tier_virtual_instance

import (
	"context"
	"errors"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourcegroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2023-07-03/galleryimageversions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/workloads/2024-09-01/sapvirtualinstances"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	computeValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/validate"
	networkValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate"
	storageValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/workloads/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this SAP Three Tier Virtual Instance.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.SAPVirtualInstanceName,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"app_location": commonschema.Location(),

		"environment": {
			Description:  "The environment type for the SAP Three Tier Virtual Instance.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(sapvirtualinstances.PossibleValuesForSAPEnvironmentType(), false),
		},

		"identity": commonschema.UserAssignedIdentityOptional(),

		"sap_fqdn": {
			Description:  "The FQDN of the SAP system.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(2, 34),
		},

		"sap_product": {
			Description:  "The SAP Product type for the SAP Three Tier Virtual Instance.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(sapvirtualinstances.PossibleValuesForSAPProductType(), false),
		},

		"three_tier_configuration": {
			Type:     pluginsdk.TypeList,
			Required: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"app_resource_group_name": commonschema.ResourceGroupName(),

					"application_server_configuration": {
						Type:     pluginsdk.TypeList,
						Required: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"instance_count": {
									Description:  "The number of instances for the Application Server.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: validation.IntAtLeast(1),
								},

								"subnet_id": {
									Description:  "The resource ID of the Subnet for the Application Server.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: networkValidate.SubnetID,
								},

								"virtual_machine_configuration": {
									Type:     pluginsdk.TypeList,
									Required: true,
									ForceNew: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"image": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												MaxItems: 1,
												ExactlyOneOf: []string{
													"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.image",
													"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.source_image_id",
												},
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"offer": {
															Description:  "The offer of the platform image or marketplace image used to create the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"publisher": {
															Description: "The publisher of the Image.",
															Type:        pluginsdk.TypeString,
															Required:    true,
															ForceNew:    true,
															ValidateFunc: validation.StringInSlice([]string{
																"RedHat",
																"SUSE",
															}, false),
														},

														"sku": {
															Description:  "The SKU of the Image.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"version": {
															Description:  "The version of the platform image or marketplace image used to create the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},
													},
												},
											},

											"os_profile": {
												Type:     pluginsdk.TypeList,
												Required: true,
												ForceNew: true,
												MaxItems: 1,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"admin_username": {
															Description:  "The name of the administrator account.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 64),
														},

														"ssh_private_key": {
															Description:  "The SSH private key that is used to authenticate with the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															Sensitive:    true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"ssh_public_key": {
															Description:  "The SSH public key that is used to authenticate with the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},
													},
												},
											},

											"source_image_id": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: galleryimageversions.ValidateImageVersionID,
												ExactlyOneOf: []string{
													"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.image",
													"three_tier_configuration.0.application_server_configuration.0.virtual_machine_configuration.0.source_image_id",
												},
											},

											"virtual_machine_size": {
												Description:  "The size of the Virtual Machine.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ForceNew:     true,
												ValidateFunc: validation.StringIsNotEmpty,
											},
										},
									},
								},
							},
						},
					},

					"central_server_configuration": {
						Type:     pluginsdk.TypeList,
						Required: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"instance_count": {
									Description:  "The number of instances for the Central Server.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: validation.IntAtLeast(1),
								},

								"subnet_id": {
									Description:  "The resource ID of the Subnet for the Central Server.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: networkValidate.SubnetID,
								},

								"virtual_machine_configuration": {
									Type:     pluginsdk.TypeList,
									Required: true,
									ForceNew: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"image": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												MaxItems: 1,
												ExactlyOneOf: []string{
													"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.image",
													"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.source_image_id",
												},
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"offer": {
															Description:  "The offer of the platform image or marketplace image used to create the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"publisher": {
															Description: "The publisher of the Image.",
															Type:        pluginsdk.TypeString,
															Required:    true,
															ForceNew:    true,
															ValidateFunc: validation.StringInSlice([]string{
																"RedHat",
																"SUSE",
															}, false),
														},

														"sku": {
															Description:  "The SKU of the Image.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"version": {
															Description:  "The version of the platform image or marketplace image used to create the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},
													},
												},
											},

											"os_profile": {
												Type:     pluginsdk.TypeList,
												Required: true,
												ForceNew: true,
												MaxItems: 1,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"admin_username": {
															Description:  "The name of the administrator account.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 64),
														},

														"ssh_private_key": {
															Description:  "The SSH public key that is used to authenticate with the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															Sensitive:    true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"ssh_public_key": {
															Description:  "The SSH private key that is used to authenticate with the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},
													},
												},
											},

											"source_image_id": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: galleryimageversions.ValidateImageVersionID,
												ExactlyOneOf: []string{
													"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.image",
													"three_tier_configuration.0.central_server_configuration.0.virtual_machine_configuration.0.source_image_id",
												},
											},

											"virtual_machine_size": {
												Description:  "The size of the Virtual Machine.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ForceNew:     true,
												ValidateFunc: validation.StringIsNotEmpty,
											},
										},
									},
								},
							},
						},
					},

					"database_server_configuration": {
						Type:     pluginsdk.TypeList,
						Required: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"instance_count": {
									Description:  "The number of instances for the Database Server.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: validation.IntAtLeast(1),
								},

								"subnet_id": {
									Description:  "The resource ID of the Subnet for the Database Server.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: networkValidate.SubnetID,
								},

								"virtual_machine_configuration": {
									Type:     pluginsdk.TypeList,
									Required: true,
									ForceNew: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"image": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												MaxItems: 1,
												ExactlyOneOf: []string{
													"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.image",
													"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.source_image_id",
												},
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"offer": {
															Description:  "The offer of the platform image or marketplace image used to create the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"publisher": {
															Description: "The publisher of the Image.",
															Type:        pluginsdk.TypeString,
															Required:    true,
															ForceNew:    true,
															ValidateFunc: validation.StringInSlice([]string{
																"RedHat",
																"SUSE",
															}, false),
														},

														"sku": {
															Description:  "The SKU of the Image.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"version": {
															Description:  "The version of the platform image or marketplace image used to create the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},
													},
												},
											},

											"os_profile": {
												Type:     pluginsdk.TypeList,
												Required: true,
												ForceNew: true,
												MaxItems: 1,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"admin_username": {
															Description:  "The name of the administrator account.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 64),
														},

														"ssh_private_key": {
															Description:  "The SSH public key that is used to authenticate with the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															Sensitive:    true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"ssh_public_key": {
															Description:  "The SSH private key that is used to authenticate with the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},
													},
												},
											},

											"source_image_id": {
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: galleryimageversions.ValidateImageVersionID,
												ExactlyOneOf: []string{
													"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.image",
													"three_tier_configuration.0.database_server_configuration.0.virtual_machine_configuration.0.source_image_id",
												},
											},

											"virtual_machine_size": {
												Description:  "The size of the Virtual Machine.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ForceNew:     true,
												ValidateFunc: validation.StringIsNotEmpty,
											},
										},
									},
								},

								"database_type": {
									Description:  "The database type for the Database Server.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ForceNew:     true,
									ValidateFunc: validation.StringInSlice(sapvirtualinstances.PossibleValuesForSAPDatabaseType(), false),
								},

								"disk_volume_configuration": {
									Type:     pluginsdk.TypeSet,
									Optional: true,
									ForceNew: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"volume_name": {
												Description: "The volume name of the database disk.",
												Type:        pluginsdk.TypeString,
												Required:    true,
												ForceNew:    true,
												ValidateFunc: validation.StringInSlice([]string{
													"backup",
													"hana/data",
													"hana/log",
													"hana/shared",
													"os",
													"usr/sap",
												}, false),
											},

											"number_of_disks": {
												Description:  "The total number of disks required for the concerned volume.",
												Type:         pluginsdk.TypeInt,
												Required:     true,
												ForceNew:     true,
												ValidateFunc: validation.IntAtLeast(1),
											},

											"size_in_gb": {
												Description: "The size of the Disk in GB.",
												Type:        pluginsdk.TypeInt,
												Required:    true,
												ForceNew:    true,
											},

											"sku_name": {
												Description:  "The name of the Disk SKU.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ForceNew:     true,
												ValidateFunc: validation.StringInSlice(sapvirtualinstances.PossibleValuesForDiskSkuName(), false),
											},
										},
									},
								},
							},
						},
					},

					"resource_names": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"application_server": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									ForceNew: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"availability_set_name": {
												Description:  "The full name for the Availability Set.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: validation.StringLenBetween(1, 80),
											},

											"virtual_machine": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"data_disk": {
															Type:     pluginsdk.TypeSet,
															Optional: true,
															ForceNew: true,
															Elem: &pluginsdk.Resource{
																Schema: map[string]*pluginsdk.Schema{
																	"volume_name": {
																		Description: "The name of the Volume.",
																		Type:        pluginsdk.TypeString,
																		Required:    true,
																		ForceNew:    true,
																		ValidateFunc: validation.StringInSlice([]string{
																			"default",
																		}, false),
																	},

																	"names": {
																		Description: "A list of full names of Data Disks per Volume.",
																		Type:        pluginsdk.TypeList,
																		Required:    true,
																		ForceNew:    true,
																		Elem: &pluginsdk.Schema{
																			Type:         pluginsdk.TypeString,
																			ValidateFunc: validation.StringLenBetween(1, 80),
																		},
																	},
																},
															},
														},

														"host_name": {
															Description:  "The full name of the host of the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 13),
														},

														"network_interface_names": {
															Description: "A list of full names for the Network Interface of the Virtual Machine.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: networkValidate.NetworkInterfaceName,
															},
														},

														"os_disk_name": {
															Description:  "The full name of the OS Disk attached to the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 80),
														},

														"virtual_machine_name": {
															Description:  "The full name of the Virtual Machine in a single server SAP system.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: computeValidate.VirtualMachineName,
														},
													},
												},
											},
										},
									},
								},

								"central_server": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									ForceNew: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"availability_set_name": {
												Description:  "The full name for the Availability Set.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: validation.StringLenBetween(1, 80),
											},

											"load_balancer": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												MaxItems: 1,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"name": {
															Description:  "The full resource name of the Load Balancer.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"backend_pool_names": {
															Description: "A list of Backend Pool names for the Load Balancer.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: validation.StringIsNotEmpty,
															},
														},

														"frontend_ip_configuration_names": {
															Description: "A list of Frontend IP Configuration names.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: validation.StringIsNotEmpty,
															},
														},

														"health_probe_names": {
															Description: "A list of Health Probe names.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: validation.StringIsNotEmpty,
															},
														},
													},
												},
											},

											"virtual_machine": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"data_disk": {
															Type:     pluginsdk.TypeSet,
															Optional: true,
															ForceNew: true,
															Elem: &pluginsdk.Resource{
																Schema: map[string]*pluginsdk.Schema{
																	"volume_name": {
																		Description: "The name of the Volume.",
																		Type:        pluginsdk.TypeString,
																		Required:    true,
																		ForceNew:    true,
																		ValidateFunc: validation.StringInSlice([]string{
																			"default",
																		}, false),
																	},

																	"names": {
																		Description: "A list of full names of Data Disks per Volume.",
																		Type:        pluginsdk.TypeList,
																		Required:    true,
																		ForceNew:    true,
																		Elem: &pluginsdk.Schema{
																			Type:         pluginsdk.TypeString,
																			ValidateFunc: validation.StringLenBetween(1, 80),
																		},
																	},
																},
															},
														},

														"host_name": {
															Description:  "The full name of the host of the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 13),
														},

														"network_interface_names": {
															Description: "A list of full names for the Network Interface of the Virtual Machine.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: networkValidate.NetworkInterfaceName,
															},
														},

														"os_disk_name": {
															Description:  "The full name of the OS Disk attached to the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 80),
														},

														"virtual_machine_name": {
															Description:  "The full name of the Virtual Machine in a single server SAP system.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: computeValidate.VirtualMachineName,
														},
													},
												},
											},
										},
									},
								},

								"database_server": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									ForceNew: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"availability_set_name": {
												Description:  "The full name for the Availability Set.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: validation.StringLenBetween(1, 80),
											},

											"load_balancer": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												MaxItems: 1,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"name": {
															Description:  "The full resource name of the Load Balancer.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},

														"backend_pool_names": {
															Description: "A list of Backend Pool names for the Load Balancer.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: validation.StringIsNotEmpty,
															},
														},

														"frontend_ip_configuration_names": {
															Description: "A list of Frontend IP Configuration names.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: validation.StringIsNotEmpty,
															},
														},

														"health_probe_names": {
															Description: "A list of Health Probe names.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: validation.StringIsNotEmpty,
															},
														},
													},
												},
											},

											"virtual_machine": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												ForceNew: true,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"data_disk": {
															Type:     pluginsdk.TypeSet,
															Optional: true,
															ForceNew: true,
															Elem: &pluginsdk.Resource{
																Schema: map[string]*pluginsdk.Schema{
																	"volume_name": {
																		Description: "The name of the Volume.",
																		Type:        pluginsdk.TypeString,
																		Required:    true,
																		ForceNew:    true,
																		ValidateFunc: validation.StringInSlice([]string{
																			"hanaData",
																			"hanaLog",
																			"hanaShared",
																			"usrSap",
																		}, false),
																	},

																	"names": {
																		Description: "A list of full names of Data Disks per Volume.",
																		Type:        pluginsdk.TypeList,
																		Required:    true,
																		ForceNew:    true,
																		Elem: &pluginsdk.Schema{
																			Type:         pluginsdk.TypeString,
																			ValidateFunc: validation.StringLenBetween(1, 80),
																		},
																	},
																},
															},
														},

														"host_name": {
															Description:  "The full name of the host of the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 13),
														},

														"network_interface_names": {
															Description: "A list of full names for the Network Interface of the Virtual Machine.",
															Type:        pluginsdk.TypeList,
															Optional:    true,
															ForceNew:    true,
															Elem: &pluginsdk.Schema{
																Type:         pluginsdk.TypeString,
																ValidateFunc: networkValidate.NetworkInterfaceName,
															},
														},

														"os_disk_name": {
															Description:  "The full name of the OS Disk attached to the Virtual Machine.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 80),
														},

														"virtual_machine_name": {
															Description:  "The full name of the Virtual Machine in a single server SAP system.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															ValidateFunc: computeValidate.VirtualMachineName,
														},
													},
												},
											},
										},
									},
								},

								"shared_storage": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									ForceNew: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"account_name": {
												Description:  "The full name of the Shared Storage Account.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: storageValidate.StorageAccountName,
											},

											"private_endpoint_name": {
												Description:  "The full name of Private Endpoint for the Shared Storage Account.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												ValidateFunc: networkValidate.PrivateLinkName,
											},
										},
									},
								},
							},
						},
					},

					"high_availability_type": {
						Description:  "The high availability type for the three tier configuration.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringInSlice(sapvirtualinstances.PossibleValuesForSAPHighAvailabilityType(), false),
					},

					"secondary_ip_enabled": {
						Description: "Whether a secondary IP address should be added to the network interface on all VMs of the SAP system being deployed.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						ForceNew:    true,
						Default:     false,
					},

					"transport_create_and_mount": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"resource_group_id": {
									Description:  "The ID of the Resource Group of the transport File Share.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ForceNew:     true,
									ValidateFunc: commonids.ValidateResourceGroupID,
								},

								"storage_account_name": {
									Description:  "The name of the Storage Account of the File Share.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ForceNew:     true,
									ValidateFunc: storageValidate.StorageAccountName,
								},
							},
						},
					},
				},
			},
		},

		"managed_resource_group_name": {
			Description:  "The name of the managed Resource Group for the SAP Three Tier Virtual Instance.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: resourcegroups.ValidateName,
		},

		"managed_resources_network_access_type": {
			Description:  "The network access type for managed resources.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(sapvirtualinstances.ManagedResourcesNetworkAccessTypePublic),
			ValidateFunc: validation.StringInSlice(sapvirtualinstances.PossibleValuesForManagedResourcesNetworkAccessType(), false),
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			rd := metadata.ResourceDiff

			if v := rd.Get("three_tier_configuration.0.database_server_configuration.0.disk_volume_configuration"); v != nil {
				diskVolumes := v.(*pluginsdk.Set).List()
				if hasDuplicateVolumeName(diskVolumes) {
					return errors.New("`volume_name` cannot be duplicated")
				}
			}

			return nil
		},
	}
}
