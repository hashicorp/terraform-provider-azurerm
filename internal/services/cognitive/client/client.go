// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountconnectionresource"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/cognitiveservicesaccounts"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/cognitiveservicesprojects"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/deployments"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectconnectionresource"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/raiblocklists"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/raipolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/common"
)

type Client struct {
	ProjectsClient                  *cognitiveservicesprojects.CognitiveServicesProjectsClient
	AccountCapabilityHostClient     *accountcapabilityhost.AccountCapabilityHostClient
	AccountConnectionResourceClient *accountconnectionresource.AccountConnectionResourceClient
	AccountsClient                  *cognitiveservicesaccounts.CognitiveServicesAccountsClient
	DeploymentsClient               *deployments.DeploymentsClient
	ProjectCapabilityHostClient     *projectcapabilityhost.ProjectCapabilityHostClient
	ProjectConnectionResourceClient *projectconnectionresource.ProjectConnectionResourceClient
	RaiBlocklistsClient             *raiblocklists.RaiBlocklistsClient
	RaiPoliciesClient               *raipolicies.RaiPoliciesClient
}

func NewClient(o *common.ClientOptions) (*Client, error) {
	accountCapabilityHostClient, err := accountcapabilityhost.NewAccountCapabilityHostClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Account Capability Host client: %+v", err)
	}
	o.Configure(accountCapabilityHostClient.Client, o.Authorizers.ResourceManager)

	accountConnectionResourceClient, err := accountconnectionresource.NewAccountConnectionResourceClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Account Connection client: %+v", err)
	}
	o.Configure(accountConnectionResourceClient.Client, o.Authorizers.ResourceManager)

	accountsClient, err := cognitiveservicesaccounts.NewCognitiveServicesAccountsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Accounts client: %+v", err)
	}
	o.Configure(accountsClient.Client, o.Authorizers.ResourceManager)

	deploymentsClient, err := deployments.NewDeploymentsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Deployments client: %+v", err)
	}
	o.Configure(deploymentsClient.Client, o.Authorizers.ResourceManager)

	projectCapabilityHostClient, err := projectcapabilityhost.NewProjectCapabilityHostClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Project Capability Host client: %+v", err)
	}
	o.Configure(projectCapabilityHostClient.Client, o.Authorizers.ResourceManager)

	projectConnectionResourceClient, err := projectconnectionresource.NewProjectConnectionResourceClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Project Connection client: %+v", err)
	}
	o.Configure(projectConnectionResourceClient.Client, o.Authorizers.ResourceManager)

	projectsClient, err := cognitiveservicesprojects.NewCognitiveServicesProjectsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Projects client: %+v", err)
	}
	o.Configure(projectsClient.Client, o.Authorizers.ResourceManager)

	raiPoliciesClient, err := raipolicies.NewRaiPoliciesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Rai Policies client: %+v", err)
	}
	o.Configure(raiPoliciesClient.Client, o.Authorizers.ResourceManager)

	raiBlobklistsClient, err := raiblocklists.NewRaiBlocklistsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Rai Blocklists client: %+v", err)
	}
	o.Configure(raiBlobklistsClient.Client, o.Authorizers.ResourceManager)

	return &Client{
		ProjectsClient:                  projectsClient,
		AccountCapabilityHostClient:     accountCapabilityHostClient,
		AccountConnectionResourceClient: accountConnectionResourceClient,
		AccountsClient:                  accountsClient,
		DeploymentsClient:               deploymentsClient,
		ProjectCapabilityHostClient:     projectCapabilityHostClient,
		ProjectConnectionResourceClient: projectConnectionResourceClient,
		RaiBlocklistsClient:             raiBlobklistsClient,
		RaiPoliciesClient:               raiPoliciesClient,
	}, nil
}
