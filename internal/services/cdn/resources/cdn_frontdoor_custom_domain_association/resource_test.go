// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_custom_domain_association_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/afddomains"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/routes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CdnFrontDoorCustomDomainAssociationResource struct{}

// NOTE: There isn't a complete test case because the basic and the
// update together equals what the complete test case would be...
func TestAccCdnFrontDoorCustomDomainAssociation_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_custom_domain_association", "test")
	r := CdnFrontDoorCustomDomainAssociationResource{}
	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
	}, "")
}

func TestAccCdnFrontDoorCustomDomainAssociation_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_custom_domain_association", "test")
	r := CdnFrontDoorCustomDomainAssociationResource{}
	r.preCheck(t)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - nothing is read back, so an import has nothing to compare
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
	})
}

// NOTE: the 'requiresImport' test is not possible on this resource

func TestAccCdnFrontDoorCustomDomainAssociation_removeAssociation(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_custom_domain_association", "test")
	r := CdnFrontDoorCustomDomainAssociationResource{}
	r.preCheck(t)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - nothing is read back, so an import has nothing to compare
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{ // azignore:AZT012 - the resource is gone by this step
			Config:             r.remove(data),
			Check:              acceptance.ComposeTestCheckFunc(),
			ExpectNonEmptyPlan: true, // since deleting this resource actually removes the linked custom domain from the route resource(s)
		},
	})
}

func TestAccCdnFrontDoorCustomDomainAssociation_removeAssociations(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_custom_domain_association", "test")
	r := CdnFrontDoorCustomDomainAssociationResource{}
	r.preCheck(t)

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - nothing is read back, so an import has nothing to compare
			Config: r.update(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{ // azignore:AZT012 - the resource is gone by this step
			Config:             r.remove(data),
			Check:              acceptance.ComposeTestCheckFunc(),
			ExpectNonEmptyPlan: true, // since deleting this resource actually removes the linked custom domain from the route resource(s)
		},
	})
}

func TestAccCdnFrontDoorCustomDomainAssociation_removeAssociationPreservesOriginPath(t *testing.T) {
	// Regression test for #29494: removing one domain association cleared the surviving route's origin path.
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_custom_domain_association", "test")
	r := CdnFrontDoorCustomDomainAssociationResource{}
	r.preCheck(t)

	base := r.frontDoorBaseConfig(data)
	const route = "azurerm_cdn_frontdoor_route.test"

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // azignore:AZT012 - association import does not populate the custom domain or route IDs
			Config: r.originPath(base, 1),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClientForResource(r.checkRouteOriginPath("contoso", "fabrikam"), route),
			),
		},
		{ // azignore:AZT012 - association import does not populate the custom domain or route IDs
			Config: r.originPath(base, 0),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				data.CheckWithClientForResource(r.checkRouteOriginPath("contoso"), route),
			),
			ExpectNonEmptyPlan: true, // The route still declares the detached fabrikam domain.
		},
	})
}

func (r CdnFrontDoorCustomDomainAssociationResource) checkRouteOriginPath(expectedDomains ...string) acceptance.ClientCheckFunc {
	return func(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) error {
		id, err := routes.ParseRouteID(state.ID)
		if err != nil {
			return err
		}

		ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()

		resp, err := cdnclient.From(clients).FrontDoorRoutesClient.Get(ctx, *id)
		if err != nil {
			return fmt.Errorf("retrieving %s: %+v", id, err)
		}
		if resp.Model == nil || resp.Model.Properties == nil {
			return fmt.Errorf("retrieving %s: missing route properties", id)
		}

		props := resp.Model.Properties
		var domains []string
		for _, ref := range pointer.From(props.CustomDomains) {
			domain, err := afddomains.ParseCustomDomainIDInsensitively(pointer.From(ref.Id))
			if err != nil {
				return err
			}
			domains = append(domains, domain.CustomDomainName)
		}
		slices.Sort(domains)

		path := pointer.From(props.OriginPath)
		if !slices.Equal(domains, expectedDomains) {
			return fmt.Errorf("expected custom domains %v on %s, got %v with `originPath` %q", expectedDomains, id, domains, path)
		}
		if path != "/something/" {
			return fmt.Errorf("expected `originPath` on %s with custom domains %v to be `/something/`, got %q", id, domains, path)
		}

		return nil
	}
}

func (r CdnFrontDoorCustomDomainAssociationResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := parse.FrontDoorCustomDomainAssociationID(state.ID)
	if err != nil {
		return nil, err
	}

	client := cdnclient.From(clients).AFDCustomDomainsClient
	customDomainId := afddomains.NewCustomDomainID(id.SubscriptionId, id.ResourceGroup, id.ProfileName, id.AssociationName)
	resp, err := client.AFDCustomDomainsGet(ctx, customDomainId)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return pointer.To(true), nil
}

func (r CdnFrontDoorCustomDomainAssociationResource) preCheck(t *testing.T) {
	if os.Getenv("ARM_TEST_DATA_RESOURCE_GROUP") == "" {
		t.Skipf("`ARM_TEST_DATA_RESOURCE_GROUP` must be set for acceptance tests!")
	}
	if os.Getenv("ARM_TEST_DNS_ZONE") == "" {
		t.Skipf("`ARM_TEST_DNS_ZONE` must be set for acceptance tests!")
	}
}

func (r CdnFrontDoorCustomDomainAssociationResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`%[1]s
resource "azurerm_storage_account" "test" {
  name                     = "acctestsa%[3]s"
  resource_group_name      = azurerm_resource_group.test.name
  location                 = azurerm_resource_group.test.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
  account_kind             = "StorageV2"
}

resource "azurerm_cdn_frontdoor_origin" "test" {
  name                          = "acctest-origin-%[2]d"
  cdn_frontdoor_origin_group_id = azurerm_cdn_frontdoor_origin_group.test.id
  enabled                       = true

  certificate_name_check_enabled = true
  host_name                      = azurerm_storage_account.test.primary_blob_host
  origin_host_header             = azurerm_storage_account.test.primary_blob_host
  priority                       = 1
  weight                         = 1
}

resource "azurerm_cdn_frontdoor_route" "contoso" {
  name                          = "acctest-contoso-%[2]d"
  cdn_frontdoor_endpoint_id     = azurerm_cdn_frontdoor_endpoint.test.id
  cdn_frontdoor_origin_group_id = azurerm_cdn_frontdoor_origin_group.test.id
  cdn_frontdoor_origin_ids      = [azurerm_cdn_frontdoor_origin.test.id]
  enabled                       = true

  depends_on = [azurerm_dns_txt_record.validation]

  https_redirect_enabled = true
  forwarding_protocol    = "HttpsOnly"
  patterns_to_match      = ["/%[3]s"]
  supported_protocols    = ["Http", "Https"]

  cdn_frontdoor_custom_domain_ids = [azurerm_cdn_frontdoor_custom_domain.contoso.id]
  link_to_default_domain          = false

  cache {
    compression_enabled           = true
    content_types_to_compress     = ["text/html", "text/javascript", "text/xml"]
    query_strings                 = ["account", "settings", "foo", "bar"]
    query_string_caching_behavior = "IgnoreSpecifiedQueryStrings"
  }
}

resource "azurerm_cdn_frontdoor_custom_domain" "contoso" {
  name                     = "acctest-contoso-%[2]d"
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

  name                = join(".", ["_dnsauth", split(".", azurerm_cdn_frontdoor_custom_domain.contoso.host_name)[0]])
  zone_name           = azurerm_dns_zone.child.name
  resource_group_name = azurerm_resource_group.test.name
  ttl                 = 300

  record {
    value = azurerm_cdn_frontdoor_custom_domain.contoso.validation_token
  }
}
`, r.frontDoorBaseConfig(data), data.RandomInteger, data.RandomStringOfLength(10))
}

func (r CdnFrontDoorCustomDomainAssociationResource) frontDoorBaseConfig(data acceptance.TestData) string {
	dnsZoneName := os.Getenv("ARM_TEST_DNS_ZONE")
	dnsZoneRG := os.Getenv("ARM_TEST_DATA_RESOURCE_GROUP")
	childZoneSuffix := data.RandomString
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cdn-afdx-%[1]d"
  location = "%[2]s"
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

resource "azurerm_cdn_frontdoor_profile" "test" {
  name                = "acctest-profile-%[1]d"
  resource_group_name = azurerm_resource_group.test.name
  sku_name            = "Standard_AzureFrontDoor"
}

resource "azurerm_cdn_frontdoor_origin_group" "test" {
  name                     = "acctest-origin-group-%[1]d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id
  session_affinity_enabled = true

  health_probe {
    interval_in_seconds = 240
    path                = "/healthProbe"
    protocol            = "Https"
    request_type        = "GET"
  }

  load_balancing {
    additional_latency_in_milliseconds = 0
    sample_size                        = 16
    successful_samples_required        = 3
  }

  restore_traffic_time_to_healed_or_new_endpoint_in_minutes = 10
}

resource "azurerm_cdn_frontdoor_endpoint" "test" {
  name                     = "acctest-endpoint-%[1]d"
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id
  enabled                  = true
}
`, data.RandomInteger, data.Locations.Primary, dnsZoneName, dnsZoneRG, childZoneSuffix)
}

func (r CdnFrontDoorCustomDomainAssociationResource) basic(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_cdn_frontdoor_custom_domain_association" "test" {
  cdn_frontdoor_custom_domain_id = azurerm_cdn_frontdoor_custom_domain.contoso.id
  cdn_frontdoor_route_ids        = [azurerm_cdn_frontdoor_route.contoso.id]
}
`, template)
}

func (r CdnFrontDoorCustomDomainAssociationResource) update(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s

resource "azurerm_cdn_frontdoor_route" "fabrikam" {
  name                          = "acctest-fabrikam-%[2]d"
  cdn_frontdoor_endpoint_id     = azurerm_cdn_frontdoor_endpoint.test.id
  cdn_frontdoor_origin_group_id = azurerm_cdn_frontdoor_origin_group.test.id
  cdn_frontdoor_origin_ids      = [azurerm_cdn_frontdoor_origin.test.id]
  enabled                       = true

  https_redirect_enabled = true
  forwarding_protocol    = "HttpsOnly"
  patterns_to_match      = ["/sub-%[3]s"]
  supported_protocols    = ["Http", "Https"]

  cdn_frontdoor_custom_domain_ids = [azurerm_cdn_frontdoor_custom_domain.contoso.id]
  link_to_default_domain          = true

  cache {
    compression_enabled           = true
    content_types_to_compress     = ["text/html", "text/javascript", "text/xml"]
    query_strings                 = ["account", "settings", "foo", "bar"]
    query_string_caching_behavior = "IgnoreSpecifiedQueryStrings"
  }
}

resource "azurerm_cdn_frontdoor_custom_domain_association" "test" {
  cdn_frontdoor_custom_domain_id = azurerm_cdn_frontdoor_custom_domain.contoso.id
  cdn_frontdoor_route_ids        = [azurerm_cdn_frontdoor_route.contoso.id, azurerm_cdn_frontdoor_route.fabrikam.id]
}
`, template, data.RandomInteger, data.RandomStringOfLength(10))
}

func (r CdnFrontDoorCustomDomainAssociationResource) remove(data acceptance.TestData) string {
	template := r.template(data)
	return fmt.Sprintf(`
%s
`, template)
}

func (r CdnFrontDoorCustomDomainAssociationResource) originPath(base string, fabrikamAssociationCount int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_cdn_frontdoor_origin" "test" {
  name                           = "acctest-origin"
  cdn_frontdoor_origin_group_id  = azurerm_cdn_frontdoor_origin_group.test.id
  certificate_name_check_enabled = true
  host_name                      = "contoso.com"
}

locals {
  domain_names = ["contoso", "fabrikam"]
}

resource "azurerm_cdn_frontdoor_custom_domain" "test" {
  count = length(local.domain_names)

  name                     = local.domain_names[count.index]
  cdn_frontdoor_profile_id = azurerm_cdn_frontdoor_profile.test.id
  dns_zone_id              = azurerm_dns_zone.child.id
  host_name                = "${local.domain_names[count.index]}.${azurerm_dns_zone.child.name}"

  tls {
    certificate_type = "ManagedCertificate"
    minimum_version  = "TLS12"
  }

  depends_on = [azurerm_dns_ns_record.delegation]
}

resource "azurerm_dns_txt_record" "validation" {
  count = length(local.domain_names)

  name                = "_dnsauth.${local.domain_names[count.index]}"
  zone_name           = azurerm_dns_zone.child.name
  resource_group_name = azurerm_resource_group.test.name
  ttl                 = 300

  record {
    value = azurerm_cdn_frontdoor_custom_domain.test[count.index].validation_token
  }
}

resource "azurerm_cdn_frontdoor_route" "test" {
  name                            = "acctest-route"
  cdn_frontdoor_endpoint_id       = azurerm_cdn_frontdoor_endpoint.test.id
  cdn_frontdoor_origin_group_id   = azurerm_cdn_frontdoor_origin_group.test.id
  cdn_frontdoor_origin_ids        = [azurerm_cdn_frontdoor_origin.test.id]
  cdn_frontdoor_custom_domain_ids = azurerm_cdn_frontdoor_custom_domain.test[*].id
  cdn_frontdoor_origin_path       = "/something/"
  patterns_to_match               = ["/*"]
  supported_protocols             = ["Https"]
  forwarding_protocol             = "HttpsOnly"
  https_redirect_enabled          = false
  link_to_default_domain          = true

  depends_on = [azurerm_dns_txt_record.validation]
}

resource "azurerm_cdn_frontdoor_custom_domain_association" "test" {
  cdn_frontdoor_custom_domain_id = azurerm_cdn_frontdoor_custom_domain.test[0].id
  cdn_frontdoor_route_ids        = [azurerm_cdn_frontdoor_route.test.id]
}

resource "azurerm_cdn_frontdoor_custom_domain_association" "fabrikam" {
  count = %d

  cdn_frontdoor_custom_domain_id = azurerm_cdn_frontdoor_custom_domain.test[1].id
  cdn_frontdoor_route_ids        = [azurerm_cdn_frontdoor_route.test.id]
}
`, base, fabrikamAssociationCount)
}
