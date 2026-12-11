// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhatopenshift

import (
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/resources/redhat_hcp_openshift_cluster"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/resources/redhat_hcp_openshift_external_auth"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/resources/redhat_hcp_openshift_node_pool"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/resources/redhat_openshift_cluster"
)

var (
	_ sdk.FrameworkServiceRegistration             = Registration{}
	_ sdk.TypedServiceRegistrationWithAGitHubLabel = Registration{}
)

type Registration struct{}

// Name is the name of this Service
func (r Registration) Name() string {
	return "Red Hat OpenShift"
}

func (r Registration) AssociatedGitHubLabel() string {
	return "service/redhatopenshift"
}

// WebsiteCategories returns a list of categories which can be used for the sidebar
func (r Registration) WebsiteCategories() []string {
	return []string{
		"Red Hat OpenShift",
	}
}

func (r Registration) Resources() []sdk.Resource {
	return []sdk.Resource{
		redhat_openshift_cluster.Resource{},
		redhat_hcp_openshift_cluster.Resource{},
		redhat_hcp_openshift_external_auth.Resource{},
		redhat_hcp_openshift_node_pool.Resource{},
	}
}

func (r Registration) DataSources() []sdk.DataSource {
	return []sdk.DataSource{}
}

func (r Registration) Actions() []func() action.Action {
	return []func() action.Action{}
}

func (r Registration) FrameworkResources() []sdk.FrameworkWrappedResource {
	return []sdk.FrameworkWrappedResource{}
}

func (r Registration) FrameworkDataSources() []sdk.FrameworkWrappedDataSource {
	return []sdk.FrameworkWrappedDataSource{}
}

func (r Registration) EphemeralResources() []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{}
}

func (r Registration) ListResources() []sdk.FrameworkListWrappedResource {
	return []sdk.FrameworkListWrappedResource{
		redhat_openshift_cluster.ListResource{},
		redhat_hcp_openshift_cluster.ListResource{},
		redhat_hcp_openshift_external_auth.ListResource{},
		redhat_hcp_openshift_node_pool.ListResource{},
	}
}
