// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_security_policy_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/securitypolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CdnFrontDoorSecurityPolicyResource struct{}

func TestAccCdnFrontDoorSecurityPolicy_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	r.preCheck(t)
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
	}, "")
}

func TestAccCdnFrontDoorSecurityPolicy_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	r.preCheck(t)
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("azurerm_cdn_frontdoor_custom_domain.test.cdn_frontdoor_profile_id"),
	})
}

func TestAccCdnFrontDoorSecurityPolicy_basicEndpoint(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicEndpoint(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func TestAccCdnFrontDoorSecurityPolicy_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	r.preCheck(t)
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

func TestAccCdnFrontDoorSecurityPolicy_requiresImportEndpoint(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basicEndpoint(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.RequiresImportErrorStep(r.requiresImportEndpoint),
	})
}

func TestAccCdnFrontDoorSecurityPolicy_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	r.preCheck(t)
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.update(data, "azurerm_cdn_frontdoor_custom_domain.update_test[0].id"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("security_policies.0.firewall.0.association.0.domain.0.active"),
		{
			Config: r.update(data, "azurerm_cdn_frontdoor_custom_domain.update_test[1].id"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("security_policies.0.firewall.0.association.0.domain.0.active"),
	})
}

func TestAccCdnFrontDoorSecurityPolicy_complete(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	r.preCheck(t)
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("azurerm_cdn_frontdoor_custom_domain.test.cdn_frontdoor_profile_id"),
	})
}

func TestAccCdnFrontDoorSecurityPolicy_completeEndpoint(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_security_policy", "test")
	r := CdnFrontDoorSecurityPolicyResource{}
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.completeEndpoint(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}

func (r CdnFrontDoorSecurityPolicyResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := securitypolicies.ParseSecurityPolicyID(state.ID)
	if err != nil {
		return nil, err
	}

	client := cdnclient.From(clients).FrontDoorSecurityPoliciesClient
	resp, err := client.Get(ctx, pointer.From(id))
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(true), nil
}

func (r CdnFrontDoorSecurityPolicyResource) preCheck(t *testing.T) {
	if os.Getenv("ARM_TEST_DATA_RESOURCE_GROUP") == "" {
		t.Skipf("`ARM_TEST_DATA_RESOURCE_GROUP` must be set for acceptance tests!")
	}
	if os.Getenv("ARM_TEST_DNS_ZONE") == "" {
		t.Skipf("`ARM_TEST_DNS_ZONE` must be set for acceptance tests!")
	}
}

func (r CdnFrontDoorSecurityPolicyResource) template(data acceptance.TestData) string {
	dnsZoneName := os.Getenv("ARM_TEST_DNS_ZONE")
	dnsZoneRG := os.Getenv("ARM_TEST_DATA_RESOURCE_GROUP")
	childZoneSuffix := data.RandomString
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cdn-afdx-%[1]d"
  location = "%s"
}

data "azurerm_dns_zone" "test" {
  name                = "%[3]s"
  resource_group_name = "%[4]s"
}

locals {
  # Create a delegated child zone inside the test RG.
  # NOTE: ARM_TEST_DNS_ZONE / ARM_TEST_DATA_RESOURCE_GROUP must refer to a real, delegated parent zone.
  child_zone_label = "%[5]s"
  child_zone_name  = join(".", [local.child_zone_label, data.azurerm_dns_zone.test.name])
}

resource "azurerm_dns_zone" "child" {
  name                = local.child_zone_name
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_dns_ns_record" "delegation" {
  name                = local.child_zone_label
  resource_group_name = data.azurerm_dns_zone.test.resource_group_name
  zone_name           = data.azurerm_dns_zone.test.name
  ttl                 = 300

  records = azurerm_dns_zone.child.name_servers
}

resource "azurerm_cdn_frontdoor_firewall_policy" "test" {
  name                              = "accTestWAF%[1]d"
  resource_group_name               = azurerm_resource_group.test.name
  sku_name                          = azurerm_cdn_frontdoor_profile.test.sku_name
  enabled                           = true
  mode                              = "Prevention"
  redirect_url                      = "https://www.fabrikam.com"
  custom_block_response_status_code = 403
  custom_block_response_body        = "PGh0bWw+CjxoZWFkZXI+PHRpdGxlPkhlbGxvPC90aXRsZT48L2hlYWRlcj4KPGJvZHk+CkhlbGxvIHdvcmxkCjwvYm9keT4KPC9odG1sPg=="

  custom_rule {
    name                           = "Rule1"
    enabled                        = true
    priority                       = 1
    rate_limit_duration_in_minutes = 1
    rate_limit_threshold           = 10
    type                           = "MatchRule"
    action                         = "Block"

    match_condition {
      match_variable     = "RemoteAddr"
      operator           = "IPMatch"
      negation_condition = false
      match_values       = ["192.168.1.0/24", "10.0.0.0/24"]
    }
  }

  managed_rule {
    type    = "DefaultRuleSet"
    version = "preview-0.1"
    action  = "Block"

    override {
      rule_group_name = "PHP"

      rule {
        rule_id = "933111"
        enabled = false
        action  = "Block"
      }
    }
  }

  managed_rule {
    type    = "BotProtection"
    version = "preview-0.1"
    action  = "Block"
  }
}

resource "azurerm_cdn_frontdoor_profile" "test" {
  name                = "accTestProfile-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Premium_AzureFrontDoor"
}

resource "azurerm_cdn_frontdoor_custom_domain" "test" {
  name                     = "accTestCustomDomain-%[1]d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  depends_on = [azurerm_dns_ns_record.delegation]

  dns_zone_id = azurerm_dns_zone.child.id
  host_name   = join(".", ["fd", azurerm_dns_zone.child.name])

  tls {
    certificate_type = "ManagedCertificate"
    minimum_version  = "TLS12"
  }
}

resource "azurerm_dns_txt_record" "validation" {
  depends_on = [azurerm_dns_ns_record.delegation]

  name                = join(".", ["_dnsauth", split(".", azurerm_cdn_frontdoor_custom_domain.test.host_name)[0]])
  zone_name           = azurerm_dns_zone.child.name
  resource_group_name = azurerm_resource_group.test.name
  ttl                 = 300

  record {
    value = azurerm_cdn_frontdoor_custom_domain.test.validation_token
  }
}
`, data.RandomInteger, data.Locations.Primary, dnsZoneName, dnsZoneRG, childZoneSuffix)
}

func (r CdnFrontDoorSecurityPolicyResource) templateEndpoint(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cdn-afdx-%[1]d"
  location = "%s"
}

resource "azurerm_cdn_frontdoor_firewall_policy" "test" {
  name                              = "accTestWAF%[1]d"
  resource_group_name               = azurerm_resource_group.test.name
  sku_name                          = azurerm_cdn_frontdoor_profile.test.sku_name
  enabled                           = true
  mode                              = "Prevention"
  redirect_url                      = "https://www.fabrikam.com"
  custom_block_response_status_code = 403
  custom_block_response_body        = "PGh0bWw+CjxoZWFkZXI+PHRpdGxlPkhlbGxvPC90aXRsZT48L2hlYWRlcj4KPGJvZHk+CkhlbGxvIHdvcmxkCjwvYm9keT4KPC9odG1sPg=="

  custom_rule {
    name                           = "Rule1"
    enabled                        = true
    priority                       = 1
    rate_limit_duration_in_minutes = 1
    rate_limit_threshold           = 10
    type                           = "MatchRule"
    action                         = "Block"

    match_condition {
      match_variable     = "RemoteAddr"
      operator           = "IPMatch"
      negation_condition = false
      match_values       = ["192.168.1.0/24", "10.0.0.0/24"]
    }
  }

  managed_rule {
    type    = "DefaultRuleSet"
    version = "preview-0.1"
    action  = "Block"

    override {
      rule_group_name = "PHP"

      rule {
        rule_id = "933111"
        enabled = false
        action  = "Block"
      }
    }
  }

  managed_rule {
    type    = "BotProtection"
    version = "preview-0.1"
    action  = "Block"
  }
}

resource "azurerm_cdn_frontdoor_profile" "test" {
  name                = "accTestProfile-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Premium_AzureFrontDoor"
}

resource "azurerm_cdn_frontdoor_endpoint" "test" {
  name                     = "acctest-cdnfdendpoint-%[1]d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r CdnFrontDoorSecurityPolicyResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_cdn_frontdoor_security_policy" "test" {
  name                     = "accTestSecPol%d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  depends_on = [azurerm_dns_txt_record.validation]

  security_policies {
    firewall {
      cdn_frontdoor_firewall_policy_id = azurerm_cdn_frontdoor_firewall_policy.test.id

      association {
        domain {
          cdn_frontdoor_domain_id = azurerm_cdn_frontdoor_custom_domain.test.id
        }

        patterns_to_match = ["/*"]
      }
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r CdnFrontDoorSecurityPolicyResource) basicEndpoint(data acceptance.TestData) string {
	template := r.templateEndpoint(data)
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_cdn_frontdoor_security_policy" "test" {
  name                     = "accTestSecPol%d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  security_policies {
    firewall {
      cdn_frontdoor_firewall_policy_id = azurerm_cdn_frontdoor_firewall_policy.test.id

      association {
        domain {
          cdn_frontdoor_domain_id = azurerm_cdn_frontdoor_endpoint.test.id
        }

        patterns_to_match = ["/*"]
      }
    }
  }
}
`, template, data.RandomInteger)
}

func (r CdnFrontDoorSecurityPolicyResource) requiresImport(data acceptance.TestData) string {
	config := r.basic(data)
	return fmt.Sprintf(`
%s

resource "azurerm_cdn_frontdoor_security_policy" "import" {
  name                     = "accTestSecPol%d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  depends_on = [azurerm_dns_txt_record.validation]

  security_policies {
    firewall {
      cdn_frontdoor_firewall_policy_id = azurerm_cdn_frontdoor_firewall_policy.test.id

      association {
        domain {
          cdn_frontdoor_domain_id = azurerm_cdn_frontdoor_custom_domain.test.id
        }

        patterns_to_match = ["/*"]
      }
    }
  }
}
`, config, data.RandomInteger)
}

func (r CdnFrontDoorSecurityPolicyResource) requiresImportEndpoint(data acceptance.TestData) string {
	config := r.basicEndpoint(data)
	return fmt.Sprintf(`
%s

resource "azurerm_cdn_frontdoor_security_policy" "import" {
  name                     = "accTestSecPol%d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  security_policies {
    firewall {
      cdn_frontdoor_firewall_policy_id = azurerm_cdn_frontdoor_firewall_policy.test.id

      association {
        domain {
          cdn_frontdoor_domain_id = azurerm_cdn_frontdoor_endpoint.test.id
        }

        patterns_to_match = ["/*"]
      }
    }
  }
}
`, config, data.RandomInteger)
}

func (r CdnFrontDoorSecurityPolicyResource) update(data acceptance.TestData, domainId string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%[1]s

resource "azurerm_cdn_frontdoor_custom_domain" "update_test" {
  count                    = 2
  name                     = "accTestCustomDomain${count.index}-%[2]d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  depends_on = [azurerm_dns_ns_record.delegation]

  dns_zone_id = azurerm_dns_zone.child.id
  host_name   = join(".", ["fd${count.index}", azurerm_dns_zone.child.name])

  tls { certificate_type = "ManagedCertificate" }
}

resource "azurerm_dns_txt_record" "validation_update" {
  count               = 2
  name                = join(".", ["_dnsauth", split(".", azurerm_cdn_frontdoor_custom_domain.update_test[count.index].host_name)[0]])
  zone_name           = azurerm_dns_zone.child.name
  resource_group_name = azurerm_resource_group.test.name
  ttl                 = 300

  record {
    value = azurerm_cdn_frontdoor_custom_domain.update_test[count.index].validation_token
  }
}

resource "azurerm_cdn_frontdoor_security_policy" "test" {
  name                     = "accTestSecPol%[2]d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  depends_on = [azurerm_dns_txt_record.validation_update]

  security_policies {
    firewall {
      cdn_frontdoor_firewall_policy_id = azurerm_cdn_frontdoor_firewall_policy.test.id

      association {
        domain {
          cdn_frontdoor_domain_id = %[3]s
        }

        patterns_to_match = ["/*"]
      }
    }
  }
}
`, r.template(data), data.RandomInteger, domainId)
}

func (r CdnFrontDoorSecurityPolicyResource) complete(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_cdn_frontdoor_security_policy" "test" {
  name                     = "accTestSecPol%d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  depends_on = [azurerm_dns_txt_record.validation]

  security_policies {
    firewall {
      cdn_frontdoor_firewall_policy_id = azurerm_cdn_frontdoor_firewall_policy.test.id

      association {
        domain {
          cdn_frontdoor_domain_id = azurerm_cdn_frontdoor_custom_domain.test.id
        }

        patterns_to_match = ["/*"]
      }
    }
  }
}
`, r.template(data), data.RandomInteger)
}

func (r CdnFrontDoorSecurityPolicyResource) completeEndpoint(data acceptance.TestData) string {
	template := r.templateEndpoint(data)
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

%s

resource "azurerm_cdn_frontdoor_security_policy" "test" {
  name                     = "accTestSecPol%d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id

  security_policies {
    firewall {
      cdn_frontdoor_firewall_policy_id = azurerm_cdn_frontdoor_firewall_policy.test.id

      association {
        domain {
          cdn_frontdoor_domain_id = azurerm_cdn_frontdoor_endpoint.test.id
        }

        patterns_to_match = ["/*"]
      }
    }
  }
}
`, template, data.RandomInteger)
}
