// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_desktop_scaling_plan_host_pool_association_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	desktopvirtualizationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/desktopvirtualization/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/desktopvirtualization/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type VirtualDesktopScalingPlanHostPoolAssociationResource struct{}

func TestAccVirtualDesktopScalingPlanAssociation_regressionTest(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_virtual_desktop_scaling_plan_host_pool_association", "test")
	r := VirtualDesktopScalingPlanAssociationResource{}
	roleAssignmentId := uuid.New().String()

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, roleAssignmentId),
		},
	}, "")
}

func TestAccVirtualDesktopScalingPlanAssociation_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_virtual_desktop_scaling_plan_host_pool_association", "test")
	r := VirtualDesktopScalingPlanHostPoolAssociationResource{}
	roleAssignmentId := uuid.New().String()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, roleAssignmentId),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("tags.%").HasValue("0"),
			),
		},
		data.ImportStep(),
	})
}

func TestAccVirtualDesktopScalingPlanAssociation_requiresImport(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_virtual_desktop_scaling_plan_host_pool_association", "test")
	r := VirtualDesktopScalingPlanHostPoolAssociationResource{}
	roleAssignmentId := uuid.New().String()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data, roleAssignmentId),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{
			Config:      r.requiresImport(data, roleAssignmentId),
			ExpectError: acceptance.RequiresImportError("azurerm_virtual_desktop_scaling_plan_host_pool_association"),
		},
	})
}

func (VirtualDesktopScalingPlanHostPoolAssociationResource) Exists(ctx context.Context, clients sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
	id, err := parse.ScalingPlanHostPoolAssociationID(state.ID)
	if err != nil {
		return nil, err
	}

	resp, err := desktopvirtualizationclient.From(clients).ScalingPlansClient.Get(ctx, id.ScalingPlan)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	found := false
	if model := resp.Model; model != nil {
		if v := model.Properties.HostPoolReferences; v != nil {
			for _, hostpool := range *v {
				if strings.EqualFold(*hostpool.HostPoolArmPath, id.HostPool.ID()) {
					found = true
				}
			}
		}
	}

	return pointer.To(found), nil
}

func (r VirtualDesktopScalingPlanHostPoolAssociationResource) basic(data acceptance.TestData, roleAssignmentId string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_virtual_desktop_scaling_plan_host_pool_association" "test" {
  host_pool_id    = azurerm_virtual_desktop_host_pool.test.id
  scaling_plan_id = azurerm_virtual_desktop_scaling_plan.test.id
  enabled         = true
  depends_on      = [azurerm_role_assignment.test]
}


`, r.planTemplate(data, roleAssignmentId))
}

func (r VirtualDesktopScalingPlanHostPoolAssociationResource) requiresImport(data acceptance.TestData, roleAssignmentId string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_virtual_desktop_scaling_plan_host_pool_association" "import" {
  host_pool_id    = azurerm_virtual_desktop_host_pool.test.id
  scaling_plan_id = azurerm_virtual_desktop_scaling_plan.test.id
  enabled         = true
  depends_on      = [azurerm_role_assignment.test]
}


`, r.basic(data, roleAssignmentId))
}

func (VirtualDesktopScalingPlanHostPoolAssociationResource) planTemplate(data acceptance.TestData, roleAssignmentId string) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

provider "azuread" {}


resource "azurerm_resource_group" "test" {
  name     = "acctestRG-vdesktop-%d"
  location = "%s"
}


data "azuread_service_principal" "test" {
  display_name = "Azure Virtual Desktop"
}

resource "azurerm_role_assignment" "test" {
  name                             = "%s"
  scope                            = azurerm_resource_group.test.id
  role_definition_name             = "Desktop Virtualization Power On Off Contributor"
  principal_id                     = data.azuread_service_principal.test.object_id
  skip_service_principal_aad_check = true
}

resource "azurerm_virtual_desktop_host_pool" "test" {
  name                 = "acctestHP%s"
  location             = azurerm_resource_group.test.location
  resource_group_name  = azurerm_resource_group.test.name
  type                 = "Pooled"
  validate_environment = true
  load_balancer_type   = "BreadthFirst"
}

resource "azurerm_virtual_desktop_scaling_plan" "test" {
  name                = "scalingPlan%x"
  location            = azurerm_resource_group.test.location
  resource_group_name = azurerm_resource_group.test.name
  friendly_name       = "Scaling Plan Test"
  description         = "Test Scaling Plan"
  time_zone           = "GMT Standard Time"
  schedule {
    name                                 = "Weekdays"
    days_of_week                         = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday"]
    ramp_up_start_time                   = "06:00"
    ramp_up_load_balancing_algorithm     = "BreadthFirst"
    ramp_up_minimum_hosts_percent        = 20
    ramp_up_capacity_threshold_percent   = 10
    peak_start_time                      = "09:00"
    peak_load_balancing_algorithm        = "BreadthFirst"
    ramp_down_start_time                 = "18:00"
    ramp_down_load_balancing_algorithm   = "BreadthFirst"
    ramp_down_minimum_hosts_percent      = 10
    ramp_down_force_logoff_users         = false
    ramp_down_wait_time_minutes          = 45
    ramp_down_notification_message       = "Please log of in the next 45 minutes..."
    ramp_down_capacity_threshold_percent = 5
    ramp_down_stop_hosts_when            = "ZeroSessions"
    off_peak_start_time                  = "22:00"
    off_peak_load_balancing_algorithm    = "BreadthFirst"
  }

  depends_on = [azurerm_role_assignment.test]


}
`, data.RandomInteger, data.Locations.Primary, roleAssignmentId, data.RandomString, data.RandomString)
}
