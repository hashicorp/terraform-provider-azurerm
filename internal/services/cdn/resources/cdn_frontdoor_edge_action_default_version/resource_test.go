// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type CdnFrontdoorEdgeActionDefaultVersionResource struct{}

func TestAccCdnFrontdoorEdgeActionDefaultVersion_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_edge_action_default_version", "test")
	r := CdnFrontdoorEdgeActionDefaultVersionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// the first version is already the default, so this only takes over managing it
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That("azurerm_cdn_frontdoor_edge_action_version.first").Key("default_version_enabled").HasValue("true"),
			),
		},
		data.ImportStep("original_cdn_frontdoor_edge_action_version_id"),
	})
}

func TestAccCdnFrontdoorEdgeActionDefaultVersion_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_edge_action_default_version", "test")
	r := CdnFrontdoorEdgeActionDefaultVersionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// making the second version the default calls `swapDefault`
			Config: r.withDefaultVersion(data, "second"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("original_cdn_frontdoor_edge_action_version_id"),
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep("original_cdn_frontdoor_edge_action_version_id"),
	})
}

func TestAccCdnFrontdoorEdgeActionDefaultVersion_destroyWithLaterVersionAsDefault(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_edge_action_default_version", "test")
	r := CdnFrontdoorEdgeActionDefaultVersionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			// the second version is destroyed before the first, which only succeeds once the default is reverted
			Config: r.withDefaultVersion(data, "second"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("original_cdn_frontdoor_edge_action_version_id").MatchesOtherKey(check.That("azurerm_cdn_frontdoor_edge_action_version.first").Key("id")),
			),
		},
		data.ImportStep("original_cdn_frontdoor_edge_action_version_id"),
	})
}

func TestAccCdnFrontdoorEdgeActionDefaultVersion_originalVersionDeleted(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_edge_action_default_version", "test")
	r := CdnFrontdoorEdgeActionDefaultVersionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withDefaultVersion(data, "second"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			// there's no version left to revert to, so destroying leaves the default unchanged
			Config: r.withoutFirstVersion(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
	})
}

func TestAccCdnFrontdoorEdgeActionDefaultVersion_originalVersionReplaced(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_edge_action_default_version", "test")
	r := CdnFrontdoorEdgeActionDefaultVersionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.withDefaultVersion(data, "second"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config: r.withoutFirstVersion(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			// the original version is gone, so the version being replaced is recorded instead
			Config: r.withThirdVersion(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("original_cdn_frontdoor_edge_action_version_id").MatchesOtherKey(check.That("azurerm_cdn_frontdoor_edge_action_version.second").Key("id")),
			),
		},
	})
}

func TestAccCdnFrontdoorEdgeActionDefaultVersion_versionFromAnotherEdgeAction(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_cdn_frontdoor_edge_action_default_version", "test")
	r := CdnFrontdoorEdgeActionDefaultVersionResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config:      r.versionFromAnotherEdgeAction(data),
			ExpectError: regexp.MustCompile("must be a version of the Edge Action specified in `cdn_frontdoor_edge_action_id`"),
		},
	})
}

func (CdnFrontdoorEdgeActionDefaultVersionResource) Exists(ctx context.Context, client *clients.Client, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := edgeactionversions.ParseEdgeActionID(state.ID)
	if err != nil {
		return nil, err
	}

	versionId, err := edgeactionversions.ParseVersionID(state.Attributes["cdn_frontdoor_edge_action_version_id"])
	if err != nil {
		return nil, err
	}

	resp, err := client.Cdn.EdgeActionVersionsClient.Get(ctx, *versionId)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", *versionId, err)
	}

	// this resource exists as long as the configured version is the default version of the Edge Action
	if resp.Model == nil || resp.Model.Properties == nil {
		return nil, fmt.Errorf("retrieving %s: `properties` was nil", *versionId)
	}

	if versionId.EdgeActionName != id.EdgeActionName {
		return pointer.To(false), nil
	}

	return pointer.To(resp.Model.Properties.IsDefaultVersion == edgeactionversions.EdgeActionIsDefaultVersionTrue), nil
}

// code returns base64 encoded JavaScript which adds a response header with the given value
func (CdnFrontdoorEdgeActionDefaultVersionResource) code(value string) string {
	js := fmt.Sprintf(`function handler(event) {
    event.response.headers["x-acctest"] = %q;
    return event;
}`, value)
	return base64.StdEncoding.EncodeToString([]byte(js))
}

func (r CdnFrontdoorEdgeActionDefaultVersionResource) edgeAction(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-cdn-eadv-%[1]d"
  location = "%[2]s"
}

resource "azurerm_cdn_frontdoor_edge_action" "test" {
  name                = "acctestea%[1]d"
  resource_group_name = azurerm_resource_group.test.name
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r CdnFrontdoorEdgeActionDefaultVersionResource) template(data acceptance.TestData) string {
	// only a version with deployed code can become the default version
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cdn_frontdoor_edge_action_version" "first" {
  name                         = "first%[2]d"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64          = "%[3]s"
}

resource "azurerm_cdn_frontdoor_edge_action_version" "second" {
  name                         = "second%[2]d"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64          = "%[4]s"

  # the first version of an Edge Action becomes its default version, which can only be
  # deleted once the other versions are gone, so this version is created after it
  depends_on = [azurerm_cdn_frontdoor_edge_action_version.first]
}
`, r.edgeAction(data), data.RandomInteger, r.code("first"), r.code("second"))
}

func (r CdnFrontdoorEdgeActionDefaultVersionResource) withoutFirstVersion(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cdn_frontdoor_edge_action_version" "second" {
  name                         = "second%[2]d"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64          = "%[3]s"
}

resource "azurerm_cdn_frontdoor_edge_action_default_version" "test" {
  cdn_frontdoor_edge_action_id         = azurerm_cdn_frontdoor_edge_action.test.id
  cdn_frontdoor_edge_action_version_id = azurerm_cdn_frontdoor_edge_action_version.second.id
}
`, r.edgeAction(data), data.RandomInteger, r.code("second"))
}

func (r CdnFrontdoorEdgeActionDefaultVersionResource) withThirdVersion(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cdn_frontdoor_edge_action_version" "second" {
  name                         = "second%[2]d"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64          = "%[3]s"
}

resource "azurerm_cdn_frontdoor_edge_action_version" "third" {
  name                         = "third%[2]d"
  cdn_frontdoor_edge_action_id = azurerm_cdn_frontdoor_edge_action.test.id
  deployment_type              = "file"
  code_file_name               = "edge_action.js"
  code_content_base64          = "%[4]s"

  depends_on = [azurerm_cdn_frontdoor_edge_action_version.second]
}

resource "azurerm_cdn_frontdoor_edge_action_default_version" "test" {
  cdn_frontdoor_edge_action_id         = azurerm_cdn_frontdoor_edge_action.test.id
  cdn_frontdoor_edge_action_version_id = azurerm_cdn_frontdoor_edge_action_version.third.id
}
`, r.edgeAction(data), data.RandomInteger, r.code("second"), r.code("third"))
}

func (r CdnFrontdoorEdgeActionDefaultVersionResource) basic(data acceptance.TestData) string {
	return r.withDefaultVersion(data, "first")
}

func (r CdnFrontdoorEdgeActionDefaultVersionResource) withDefaultVersion(data acceptance.TestData, defaultVersion string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_cdn_frontdoor_edge_action_default_version" "test" {
  cdn_frontdoor_edge_action_id         = azurerm_cdn_frontdoor_edge_action.test.id
  cdn_frontdoor_edge_action_version_id = azurerm_cdn_frontdoor_edge_action_version.%s.id
}
`, r.template(data), defaultVersion)
}

func (r CdnFrontdoorEdgeActionDefaultVersionResource) versionFromAnotherEdgeAction(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azurerm_cdn_frontdoor_edge_action" "other" {
  name                = "acctesteaother%[2]d"
  resource_group_name = azurerm_resource_group.test.name
}

resource "azurerm_cdn_frontdoor_edge_action_default_version" "test" {
  cdn_frontdoor_edge_action_id         = azurerm_cdn_frontdoor_edge_action.other.id
  cdn_frontdoor_edge_action_version_id = azurerm_cdn_frontdoor_edge_action_version.first.id
}
`, r.template(data), data.RandomInteger)
}
