// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_gi_minor_versions_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
)

type GiMinorVersionsDataSource struct{}

func TestAccGiMinorVersionsDataSource_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_oracle_gi_minor_versions", "test")
	r := GiMinorVersionsDataSource{}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data, "26.0.0.0"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("versions.0.id").IsNotEmpty(),
				check.That(data.ResourceName).Key("versions.0.name").IsNotEmpty(),
				check.That(data.ResourceName).Key("versions.0.version").IsNotEmpty(),
				check.That(data.ResourceName).Key("versions.0.grid_image_ocid").IsNotEmpty(),
			),
		},
	})
}

func (GiMinorVersionsDataSource) basic(data acceptance.TestData, version string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

data "azurerm_oracle_gi_minor_versions" "test" {
  location                    = %q
  grid_infrastructure_version = %q
  shape_family                = "EXADB_XS"
  zone                        = "1"
}
`, data.Locations.Primary, version)
}
