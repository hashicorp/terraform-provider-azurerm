// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_openshift_cluster_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2025-07-25/openshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type RedhatOpenshiftClusterResource struct{}

func TestAccRedhatOpenshiftCluster_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccRedhatOpenshiftCluster_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
		{
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_private(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.private(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_userDefinedRouting(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.userDefinedRouting(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_encryptionAtHost(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.encryptionAtHost(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_preconfiguredNetworkSecurityGroup(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.preconfiguredNetworkSecurityGroup(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_pullSecret(t *testing.T) {
	// the pull secret can be generated from https://console.redhat.com/openshift/install/pull-secret
	pullSecret := os.Getenv("ARM_TEST_ARO_PULL_SECRET")
	if pullSecret == "" {
		t.Skip("skip the test due to missing environment variable ARM_TEST_ARO_PULL_SECRET")
	}

	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.pullSecret(data, pullSecret),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret", "cluster_profile.0.pull_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_basicWithFipsEnabled(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicWithFipsEnabled(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImport),
	})
}

func TestAccRedhatOpenshiftCluster_basicResourceGroupName(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicResourceGroupName(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_loadBalancerProfile(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.loadBalancerProfile(data, 2),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("network_profile.0.load_balancer_profile.0.effective_outbound_ips.#").Exists(),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
		{
			Config: r.loadBalancerProfile(data, 5),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
		{
			Config: r.loadBalancerProfile(data, 2),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("network_profile.0.load_balancer_profile.0.effective_outbound_ips.#").Exists(),
			),
		},
		data.ImportStep("service_principal.0.client_secret"),
	})
}

func TestAccRedhatOpenshiftCluster_platformWorkloadIdentity(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_redhat_openshift_cluster", "test")
	r := RedhatOpenshiftClusterResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.platformWorkloadIdentity(data, "first"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		// Update only tags to verify update works for unchanged configs.
		{
			Config: r.platformWorkloadIdentity(data, "second"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.platformWorkloadIdentityUpdate(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config:      r.platformWorkloadIdentity(data, "second"),
			ExpectError: regexp.MustCompile("`platform_workload_identity_profile.0.upgradeable_to` cannot be removed once set"),
		},
	})
}

func (t RedhatOpenshiftClusterResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := openshiftclusters.ParseOpenShiftClusterID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := redhatopenshiftclient.From(clients).OpenShiftClustersClient.Get(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("reading Red Hat Openshift Cluster (%s): %+v", id.String(), err)
	}

	return pointer.To(resp.Model != nil), nil
}

func (r RedhatOpenshiftClusterResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
  %[1]s

resource "azurerm_redhat_openshift_cluster" "import" {
  name                = azurerm_redhat_openshift_cluster.test.name
  resource_group_name = azurerm_redhat_openshift_cluster.test.resource_group_name
  location            = azurerm_redhat_openshift_cluster.test.location

  cluster_profile {
    domain  = azurerm_redhat_openshift_cluster.test.cluster_profile.0.domain
    version = azurerm_redhat_openshift_cluster.test.cluster_profile.0.version
  }

  network_profile {
    pod_cidr     = azurerm_redhat_openshift_cluster.test.network_profile.0.pod_cidr
    service_cidr = azurerm_redhat_openshift_cluster.test.network_profile.0.service_cidr
  }

  main_profile {
    vm_size   = azurerm_redhat_openshift_cluster.test.main_profile.0.vm_size
    subnet_id = azurerm_redhat_openshift_cluster.test.main_profile.0.subnet_id
  }

  api_server_profile {
    visibility = azurerm_redhat_openshift_cluster.test.api_server_profile.0.visibility
  }

  ingress_profile {
    visibility = azurerm_redhat_openshift_cluster.test.ingress_profile.0.visibility
  }

  worker_profile {
    vm_size      = azurerm_redhat_openshift_cluster.test.worker_profile.0.vm_size
    disk_size_gb = azurerm_redhat_openshift_cluster.test.worker_profile.0.disk_size_gb
    node_count   = azurerm_redhat_openshift_cluster.test.worker_profile.0.node_count
    subnet_id    = azurerm_redhat_openshift_cluster.test.worker_profile.0.subnet_id
  }

  service_principal {
    client_id     = azurerm_redhat_openshift_cluster.test.service_principal.0.client_id
    client_secret = azurerm_redhat_openshift_cluster.test.service_principal.0.client_secret
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
  `, r.basic(data))
}

func (r RedhatOpenshiftClusterResource) update(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azuread_application" "test2" {
  display_name = "acctest-aro-2-%[2]d"
}

resource "azuread_service_principal" "test2" {
  client_id = azuread_application.test2.client_id
}

resource "azuread_service_principal_password" "test2" {
  service_principal_id = azuread_service_principal.test2.id
}

resource "azurerm_role_assignment" "role_network3" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Network Contributor"
  principal_id         = azuread_service_principal.test2.object_id
}

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  service_principal {
    client_id     = azuread_application.test2.client_id
    client_secret = azuread_service_principal_password.test2.value
  }

  tags = {
    foo = "bar"
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
    azurerm_role_assignment.role_network3,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) pullSecret(data acceptance.TestData, pullSecret string) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain      = "aro-%[3]s.com"
    version     = "4.19.20"
    pull_secret = <<SECRET
%[4]s
SECRET
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString, pullSecret)
}

func (r RedhatOpenshiftClusterResource) userDefinedRouting(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr      = "10.128.0.0/14"
    service_cidr  = "172.30.0.0/16"
    outbound_type = "UserDefinedRouting"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  api_server_profile {
    visibility = "Private"
  }

  ingress_profile {
    visibility = "Private"
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) private(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  api_server_profile {
    visibility = "Private"
  }

  ingress_profile {
    visibility = "Private"
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) basicWithFipsEnabled(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain       = "aro-%[3]s.com"
    version      = "4.19.20"
    fips_enabled = true
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) preconfiguredNetworkSecurityGroup(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_network_security_group" "test" {
  name                = "test-network-security-group"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_network_security_rule" "test_allow_all_inbound" {
  name                        = "test_allow_all_inbound"
  resource_group_name         = azurerm_resource_group.test.name
  priority                    = 100
  direction                   = "Inbound"
  access                      = "Allow"
  protocol                    = "*"
  source_port_range           = "*"
  destination_port_range      = "*"
  source_address_prefix       = "*"
  destination_address_prefix  = "*"
  network_security_group_name = azurerm_network_security_group.test.name
}

resource "azurerm_network_security_rule" "test_allow_all_outbound" {
  name                        = "test_allow_all_outbound"
  resource_group_name         = azurerm_resource_group.test.name
  priority                    = 100
  direction                   = "Outbound"
  access                      = "Allow"
  protocol                    = "*"
  source_port_range           = "*"
  destination_port_range      = "*"
  source_address_prefix       = "*"
  destination_address_prefix  = "*"
  network_security_group_name = azurerm_network_security_group.test.name
}

resource "azurerm_subnet_network_security_group_association" "test_main" {
  subnet_id                 = azurerm_subnet.main_subnet.id
  network_security_group_id = azurerm_network_security_group.test.id
}

resource "azurerm_subnet_network_security_group_association" "test_worker" {
  subnet_id                 = azurerm_subnet.worker_subnet.id
  network_security_group_id = azurerm_network_security_group.test.id
}

resource "azurerm_role_assignment" "role_network3" {
  scope                = azurerm_network_security_group.test.id
  role_definition_name = "Network Contributor"
  principal_id         = azuread_service_principal.test.object_id
}

resource "azurerm_role_assignment" "role_network4" {
  scope                = azurerm_network_security_group.test.id
  role_definition_name = "Network Contributor"
  principal_id         = data.azuread_service_principal.redhatopenshift.object_id
}

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr                                     = "10.128.0.0/14"
    service_cidr                                 = "172.30.0.0/16"
    preconfigured_network_security_group_enabled = true
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
    azurerm_role_assignment.role_network3,
    azurerm_role_assignment.role_network4,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) encryptionAtHost(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_key_vault" "test" {
  name                        = "acctestKV-%[3]s"
  location                    = azurerm_resource_group.test.location
  resource_group_name         = azurerm_resource_group.test.name
  rbac_authorization_enabled  = false
  tenant_id                   = data.azurerm_client_config.test.tenant_id
  sku_name                    = "premium"
  enabled_for_disk_encryption = true
  purge_protection_enabled    = true
  soft_delete_retention_days  = 7
}

resource "azurerm_key_vault_access_policy" "service-principal" {
  key_vault_id = azurerm_key_vault.test.id
  tenant_id    = data.azurerm_client_config.test.tenant_id
  object_id    = data.azurerm_client_config.test.object_id

  key_permissions = [
    "Create",
    "Delete",
    "Get",
    "GetRotationPolicy",
    "Purge",
    "Update",
  ]
}

resource "azurerm_key_vault_key" "test" {
  name         = "acctestkvkey%[3]s"
  key_vault_id = azurerm_key_vault.test.id
  key_type     = "RSA"
  key_size     = 2048

  key_opts = [
    "decrypt",
    "encrypt",
    "sign",
    "unwrapKey",
    "verify",
    "wrapKey",
  ]

  depends_on = [
    azurerm_key_vault_access_policy.service-principal
  ]
}

resource "azurerm_disk_encryption_set" "test" {
  name                = "acctestdes-%[2]d"
  resource_group_name = azurerm_resource_group.test.name
  location            = azurerm_resource_group.test.location
  key_vault_key_id    = azurerm_key_vault_key.test.id

  identity {
    type = "SystemAssigned"
  }
}

resource "azurerm_key_vault_access_policy" "disk_encryption" {
  key_vault_id = azurerm_key_vault.test.id
  tenant_id    = azurerm_disk_encryption_set.test.identity.0.tenant_id
  object_id    = azurerm_disk_encryption_set.test.identity.0.principal_id

  key_permissions = [
    "Get",
    "WrapKey",
    "UnwrapKey"
  ]
}

resource "azurerm_role_assignment" "disk_encryption_reader1" {
  scope                = azurerm_disk_encryption_set.test.id
  role_definition_name = "Reader"
  principal_id         = azuread_service_principal.test.object_id
}

resource "azurerm_role_assignment" "disk_encryption_reader2" {
  scope                = azurerm_disk_encryption_set.test.id
  role_definition_name = "Reader"
  principal_id         = data.azuread_service_principal.redhatopenshift.object_id
}

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  main_profile {
    vm_size                    = "Standard_D8s_v3"
    subnet_id                  = azurerm_subnet.main_subnet.id
    encryption_at_host_enabled = true
    disk_encryption_set_id     = azurerm_disk_encryption_set.test.id
  }

  worker_profile {
    vm_size                    = "Standard_D4s_v3"
    disk_size_gb               = 128
    node_count                 = 3
    subnet_id                  = azurerm_subnet.worker_subnet.id
    encryption_at_host_enabled = true
    disk_encryption_set_id     = azurerm_disk_encryption_set.test.id
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_key_vault_access_policy.disk_encryption,
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
    azurerm_role_assignment.disk_encryption_reader1,
    azurerm_role_assignment.disk_encryption_reader2,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) basicResourceGroupName(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain                      = "aro-%[3]s.com"
    version                     = "4.19.20"
    managed_resource_group_name = "acctestrg-aro-infra-%[3]s"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
  `, r.template(data), data.RandomInteger, data.RandomString)
}

func (r RedhatOpenshiftClusterResource) loadBalancerProfile(data acceptance.TestData, managedOutboundIpCount int) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[2]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"

    load_balancer_profile {
      managed_outbound_ip_count = %[4]d
    }
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  service_principal {
    client_id     = azuread_application.test.client_id
    client_secret = azuread_service_principal_password.test.value
  }

  depends_on = [
    azurerm_role_assignment.role_network1,
    azurerm_role_assignment.role_network2,
  ]
}
    `, r.template(data), data.RandomInteger, data.RandomString, managedOutboundIpCount)
}

func (r RedhatOpenshiftClusterResource) platformWorkloadIdentity(data acceptance.TestData, environment string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

provider "azuread" {}

data "azuread_service_principal" "redhatopenshift" {
  // This is the Azure Red Hat OpenShift RP service principal id, use datasource to prevent deleting by accident
  client_id = "f1dd0a37-89c6-4e07-bcd1-ffd3d43d8875"
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aro-%[1]d"
  location = "%[2]s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctestvirtnet%[1]d"
  address_space       = ["10.0.0.0/22"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "main_subnet" {
  name                 = "main-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/23"]

  service_endpoint {
    service = "Microsoft.Storage"
  }

  service_endpoint {
    service = "Microsoft.ContainerRegistry"
  }

  private_link_service_network_policies_enabled = false
}

resource "azurerm_subnet" "worker_subnet" {
  name                 = "worker-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/23"]

  service_endpoint {
    service = "Microsoft.Storage"
  }

  service_endpoint {
    service = "Microsoft.ContainerRegistry"
  }
}

resource "azurerm_user_assigned_identity" "cluster" {
  name                = "acctest-aro-cluster-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "ccm" {
  name                = "acctest-aro-ccm-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "ingress" {
  name                = "acctest-aro-ingress-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "machine_api" {
  name                = "acctest-aro-machine-api-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "disk_csi" {
  name                = "acctest-aro-disk-csi-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "cloud_network" {
  name                = "acctest-aro-cloud-network-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "image_registry" {
  name                = "acctest-aro-image-registry-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "file_csi" {
  name                = "acctest-aro-file-csi-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "aro_operator" {
  name                = "acctest-aro-operator-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

locals {
  cluster_federated_credential_scopes = [
    azurerm_user_assigned_identity.aro_operator.id,
    azurerm_user_assigned_identity.ccm.id,
    azurerm_user_assigned_identity.cloud_network.id,
    azurerm_user_assigned_identity.disk_csi.id,
    azurerm_user_assigned_identity.file_csi.id,
    azurerm_user_assigned_identity.image_registry.id,
    azurerm_user_assigned_identity.ingress.id,
    azurerm_user_assigned_identity.machine_api.id,
  ]
}

resource "azurerm_role_assignment" "cluster_federated_credential" {
  count                = length(local.cluster_federated_credential_scopes)
  scope                = local.cluster_federated_credential_scopes[count.index]
  role_definition_name = "Azure Red Hat OpenShift Federated Credential"
  principal_id         = azurerm_user_assigned_identity.cluster.principal_id
}

resource "azurerm_role_assignment" "ccm_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cloud Controller Manager"
  principal_id         = azurerm_user_assigned_identity.ccm.principal_id
}

resource "azurerm_role_assignment" "ccm_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cloud Controller Manager"
  principal_id         = azurerm_user_assigned_identity.ccm.principal_id
}

resource "azurerm_role_assignment" "ingress_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cluster Ingress Operator"
  principal_id         = azurerm_user_assigned_identity.ingress.principal_id
}

resource "azurerm_role_assignment" "ingress_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cluster Ingress Operator"
  principal_id         = azurerm_user_assigned_identity.ingress.principal_id
}

resource "azurerm_role_assignment" "machine_api_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Machine API Operator"
  principal_id         = azurerm_user_assigned_identity.machine_api.principal_id
}

resource "azurerm_role_assignment" "machine_api_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Machine API Operator"
  principal_id         = azurerm_user_assigned_identity.machine_api.principal_id
}

resource "azurerm_role_assignment" "cloud_network_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift Network Operator"
  principal_id         = azurerm_user_assigned_identity.cloud_network.principal_id
}

resource "azurerm_role_assignment" "file_csi_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift File Storage Operator"
  principal_id         = azurerm_user_assigned_identity.file_csi.principal_id
}

resource "azurerm_role_assignment" "image_registry_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift Image Registry Operator"
  principal_id         = azurerm_user_assigned_identity.image_registry.principal_id
}

resource "azurerm_role_assignment" "aro_operator_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Service Operator"
  principal_id         = azurerm_user_assigned_identity.aro_operator.principal_id
}

resource "azurerm_role_assignment" "aro_operator_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Service Operator"
  principal_id         = azurerm_user_assigned_identity.aro_operator.principal_id
}

resource "azurerm_role_assignment" "arorp_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift First Party Network"
  principal_id         = data.azuread_service_principal.redhatopenshift.object_id
}

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.cluster.id]
  }

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  platform_workload_identity_profile {
    platform_workload_identity {
      name        = "cloud-controller-manager"
      identity_id = azurerm_user_assigned_identity.ccm.id
    }
    platform_workload_identity {
      name        = "ingress"
      identity_id = azurerm_user_assigned_identity.ingress.id
    }
    platform_workload_identity {
      name        = "machine-api"
      identity_id = azurerm_user_assigned_identity.machine_api.id
    }
    platform_workload_identity {
      name        = "disk-csi-driver"
      identity_id = azurerm_user_assigned_identity.disk_csi.id
    }
    platform_workload_identity {
      name        = "cloud-network-config"
      identity_id = azurerm_user_assigned_identity.cloud_network.id
    }
    platform_workload_identity {
      name        = "image-registry"
      identity_id = azurerm_user_assigned_identity.image_registry.id
    }
    platform_workload_identity {
      name        = "file-csi-driver"
      identity_id = azurerm_user_assigned_identity.file_csi.id
    }
    platform_workload_identity {
      name        = "aro-operator"
      identity_id = azurerm_user_assigned_identity.aro_operator.id
    }
  }

  tags = {
    environment = "%[4]s"
  }

  depends_on = [
    azurerm_role_assignment.cluster_federated_credential,
    azurerm_role_assignment.ccm_master_subnet,
    azurerm_role_assignment.ccm_worker_subnet,
    azurerm_role_assignment.ingress_master_subnet,
    azurerm_role_assignment.ingress_worker_subnet,
    azurerm_role_assignment.machine_api_master_subnet,
    azurerm_role_assignment.machine_api_worker_subnet,
    azurerm_role_assignment.cloud_network_vnet,
    azurerm_role_assignment.file_csi_vnet,
    azurerm_role_assignment.image_registry_vnet,
    azurerm_role_assignment.aro_operator_master_subnet,
    azurerm_role_assignment.aro_operator_worker_subnet,
    azurerm_role_assignment.arorp_vnet,
  ]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString, environment)
}

func (r RedhatOpenshiftClusterResource) platformWorkloadIdentityUpdate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

provider "azuread" {}

data "azuread_service_principal" "redhatopenshift" {
  // This is the Azure Red Hat OpenShift RP service principal id, use datasource to prevent deleting by accident
  client_id = "f1dd0a37-89c6-4e07-bcd1-ffd3d43d8875"
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aro-%[1]d"
  location = "%[2]s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctestvirtnet%[1]d"
  address_space       = ["10.0.0.0/22"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "main_subnet" {
  name                 = "main-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/23"]

  service_endpoint {
    service = "Microsoft.Storage"
  }

  service_endpoint {
    service = "Microsoft.ContainerRegistry"
  }

  private_link_service_network_policies_enabled = false
}

resource "azurerm_subnet" "worker_subnet" {
  name                 = "worker-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/23"]

  service_endpoint {
    service = "Microsoft.Storage"
  }

  service_endpoint {
    service = "Microsoft.ContainerRegistry"
  }
}

resource "azurerm_user_assigned_identity" "cluster" {
  name                = "acctest-aro-cluster-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "ccm" {
  name                = "acctest-aro-ccm-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "ingress" {
  name                = "acctest-aro-ingress-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "ingress_update" {
  name                = "acctest-aro-ingress-update-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "machine_api" {
  name                = "acctest-aro-machine-api-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "disk_csi" {
  name                = "acctest-aro-disk-csi-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "cloud_network" {
  name                = "acctest-aro-cloud-network-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "image_registry" {
  name                = "acctest-aro-image-registry-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "file_csi" {
  name                = "acctest-aro-file-csi-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_user_assigned_identity" "aro_operator" {
  name                = "acctest-aro-operator-%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

locals {
  cluster_federated_credential_scopes = [
    azurerm_user_assigned_identity.aro_operator.id,
    azurerm_user_assigned_identity.ccm.id,
    azurerm_user_assigned_identity.cloud_network.id,
    azurerm_user_assigned_identity.disk_csi.id,
    azurerm_user_assigned_identity.file_csi.id,
    azurerm_user_assigned_identity.image_registry.id,
    azurerm_user_assigned_identity.ingress.id,
    azurerm_user_assigned_identity.ingress_update.id,
    azurerm_user_assigned_identity.machine_api.id,
  ]
}

resource "azurerm_role_assignment" "cluster_federated_credential" {
  count                = length(local.cluster_federated_credential_scopes)
  scope                = local.cluster_federated_credential_scopes[count.index]
  role_definition_name = "Azure Red Hat OpenShift Federated Credential"
  principal_id         = azurerm_user_assigned_identity.cluster.principal_id
}

resource "azurerm_role_assignment" "ccm_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cloud Controller Manager"
  principal_id         = azurerm_user_assigned_identity.ccm.principal_id
}

resource "azurerm_role_assignment" "ccm_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cloud Controller Manager"
  principal_id         = azurerm_user_assigned_identity.ccm.principal_id
}

resource "azurerm_role_assignment" "ingress_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cluster Ingress Operator"
  principal_id         = azurerm_user_assigned_identity.ingress.principal_id
}

resource "azurerm_role_assignment" "ingress_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cluster Ingress Operator"
  principal_id         = azurerm_user_assigned_identity.ingress.principal_id
}

resource "azurerm_role_assignment" "ingress_update_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cluster Ingress Operator"
  principal_id         = azurerm_user_assigned_identity.ingress_update.principal_id
}

resource "azurerm_role_assignment" "ingress_update_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Cluster Ingress Operator"
  principal_id         = azurerm_user_assigned_identity.ingress_update.principal_id
}

resource "azurerm_role_assignment" "machine_api_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Machine API Operator"
  principal_id         = azurerm_user_assigned_identity.machine_api.principal_id
}

resource "azurerm_role_assignment" "machine_api_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Machine API Operator"
  principal_id         = azurerm_user_assigned_identity.machine_api.principal_id
}

resource "azurerm_role_assignment" "cloud_network_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift Network Operator"
  principal_id         = azurerm_user_assigned_identity.cloud_network.principal_id
}

resource "azurerm_role_assignment" "file_csi_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift File Storage Operator"
  principal_id         = azurerm_user_assigned_identity.file_csi.principal_id
}

resource "azurerm_role_assignment" "image_registry_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift Image Registry Operator"
  principal_id         = azurerm_user_assigned_identity.image_registry.principal_id
}

resource "azurerm_role_assignment" "aro_operator_master_subnet" {
  scope                = azurerm_subnet.main_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Service Operator"
  principal_id         = azurerm_user_assigned_identity.aro_operator.principal_id
}

resource "azurerm_role_assignment" "aro_operator_worker_subnet" {
  scope                = azurerm_subnet.worker_subnet.id
  role_definition_name = "Azure Red Hat OpenShift Service Operator"
  principal_id         = azurerm_user_assigned_identity.aro_operator.principal_id
}

resource "azurerm_role_assignment" "arorp_vnet" {
  scope                = azurerm_virtual_network.test.id
  role_definition_name = "Azure Red Hat OpenShift First Party Network"
  principal_id         = data.azuread_service_principal.redhatopenshift.object_id
}

resource "azurerm_redhat_openshift_cluster" "test" {
  name                = "acctestaro%[1]d"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.cluster.id]
  }

  cluster_profile {
    domain  = "aro-%[3]s.com"
    version = "4.19.20"
  }

  network_profile {
    pod_cidr     = "10.128.0.0/14"
    service_cidr = "172.30.0.0/16"
  }

  main_profile {
    vm_size   = "Standard_D8s_v3"
    subnet_id = azurerm_subnet.main_subnet.id
  }

  api_server_profile {
    visibility = "Public"
  }

  ingress_profile {
    visibility = "Public"
  }

  worker_profile {
    vm_size      = "Standard_D4s_v3"
    disk_size_gb = 128
    node_count   = 3
    subnet_id    = azurerm_subnet.worker_subnet.id
  }

  platform_workload_identity_profile {
    upgradeable_to = "4.20.20"

    platform_workload_identity {
      name        = "cloud-controller-manager"
      identity_id = azurerm_user_assigned_identity.ccm.id
    }
    platform_workload_identity {
      name        = "ingress"
      identity_id = azurerm_user_assigned_identity.ingress_update.id
    }
    platform_workload_identity {
      name        = "machine-api"
      identity_id = azurerm_user_assigned_identity.machine_api.id
    }
    platform_workload_identity {
      name        = "disk-csi-driver"
      identity_id = azurerm_user_assigned_identity.disk_csi.id
    }
    platform_workload_identity {
      name        = "cloud-network-config"
      identity_id = azurerm_user_assigned_identity.cloud_network.id
    }
    platform_workload_identity {
      name        = "image-registry"
      identity_id = azurerm_user_assigned_identity.image_registry.id
    }
    platform_workload_identity {
      name        = "file-csi-driver"
      identity_id = azurerm_user_assigned_identity.file_csi.id
    }
    platform_workload_identity {
      name        = "aro-operator"
      identity_id = azurerm_user_assigned_identity.aro_operator.id
    }
  }

  depends_on = [
    azurerm_role_assignment.cluster_federated_credential,
    azurerm_role_assignment.ccm_master_subnet,
    azurerm_role_assignment.ccm_worker_subnet,
    azurerm_role_assignment.ingress_master_subnet,
    azurerm_role_assignment.ingress_worker_subnet,
    azurerm_role_assignment.ingress_update_master_subnet,
    azurerm_role_assignment.ingress_update_worker_subnet,
    azurerm_role_assignment.machine_api_master_subnet,
    azurerm_role_assignment.machine_api_worker_subnet,
    azurerm_role_assignment.cloud_network_vnet,
    azurerm_role_assignment.file_csi_vnet,
    azurerm_role_assignment.image_registry_vnet,
    azurerm_role_assignment.aro_operator_master_subnet,
    azurerm_role_assignment.aro_operator_worker_subnet,
    azurerm_role_assignment.arorp_vnet,
  ]
}
`, data.RandomInteger, data.Locations.Primary, data.RandomString)
}

func (RedhatOpenshiftClusterResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    key_vault {
      recover_soft_deleted_key_vaults    = false
      purge_soft_delete_on_destroy       = false
      purge_soft_deleted_keys_on_destroy = false
    }
  }
}

provider "azuread" {}

data "azurerm_client_config" "test" {}

data "azuread_client_config" "test" {}

resource "azuread_application" "test" {
  display_name = "acctest-aro-%[1]d"
}

resource "azuread_service_principal" "test" {
  client_id = azuread_application.test.client_id
}

resource "azuread_service_principal_password" "test" {
  service_principal_id = azuread_service_principal.test.id
}

data "azuread_service_principal" "redhatopenshift" {
  // This is the Azure Red Hat OpenShift RP service principal id, use datasource to prevent deleting by accident
  client_id = "f1dd0a37-89c6-4e07-bcd1-ffd3d43d8875"
}

resource "azurerm_role_assignment" "role_network1" {
  scope                = azurerm_resource_group.test.id
  role_definition_name = "Network Contributor"
  principal_id         = azuread_service_principal.test.object_id
}

resource "azurerm_role_assignment" "role_network2" {
  scope                = azurerm_resource_group.test.id
  role_definition_name = "Network Contributor"
  principal_id         = data.azuread_service_principal.redhatopenshift.object_id
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-aro-%[1]d"
  location = "%[2]s"
}

resource "azurerm_virtual_network" "test" {
  name                = "acctestvirtnet%[1]d"
  address_space       = ["10.0.0.0/22"]
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_subnet" "main_subnet" {
  name                 = "main-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.0.0/23"]
  service_endpoint {
    service = "Microsoft.Storage"
  }

  service_endpoint {
    service = "Microsoft.ContainerRegistry"
  }

  private_link_service_network_policies_enabled = false
}

resource "azurerm_subnet" "worker_subnet" {
  name                 = "worker-subnet-%[1]d"
  resource_group_name  = azurerm_resource_group.test.name
  virtual_network_name = azurerm_virtual_network.test.name
  address_prefixes     = ["10.0.2.0/23"]
  service_endpoint {
    service = "Microsoft.Storage"
  }

  service_endpoint {
    service = "Microsoft.ContainerRegistry"
  }
}
 `, data.RandomInteger, data.Locations.Primary)
}
