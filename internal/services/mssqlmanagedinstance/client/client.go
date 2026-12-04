// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"fmt"

	"github.com/Azure/azure-sdk-for-go/services/preview/sql/mgmt/v5.0/sql" //nolint:staticcheck
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/distributedavailabilitygroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/instancefailovergroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedbackupshorttermretentionpolicies"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/manageddatabases"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedinstanceadministrators"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedinstanceazureadonlyauthentications"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedinstanceencryptionprotectors"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedinstancekeys"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedinstancelongtermretentionpolicies"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedinstances"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedinstancevulnerabilityassessments"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/managedserversecurityalertpolicies"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/startstopmanagedinstanceschedules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/common"
)

type Client struct {
	ManagedDatabasesClient                             *manageddatabases.ManagedDatabasesClient
	ManagedInstancesClient                             *managedinstances.ManagedInstancesClient
	ManagedInstancesLongTermRetentionPoliciesClient    *managedinstancelongtermretentionpolicies.ManagedInstanceLongTermRetentionPoliciesClient
	ManagedInstancesShortTermRetentionPoliciesClient   *managedbackupshorttermretentionpolicies.ManagedBackupShortTermRetentionPoliciesClient
	ManagedInstanceVulnerabilityAssessmentsClient      *managedinstancevulnerabilityassessments.ManagedInstanceVulnerabilityAssessmentsClient
	ManagedInstanceServerSecurityAlertPoliciesClient   *managedserversecurityalertpolicies.ManagedServerSecurityAlertPoliciesClient
	ManagedInstanceAdministratorsClient                *managedinstanceadministrators.ManagedInstanceAdministratorsClient
	ManagedInstanceAzureADOnlyAuthenticationsClient    *managedinstanceazureadonlyauthentications.ManagedInstanceAzureADOnlyAuthenticationsClient
	ManagedInstanceDistributedAvailabilityGroupsClient *distributedavailabilitygroups.DistributedAvailabilityGroupsClient
	ManagedInstanceEncryptionProtectorClient           *managedinstanceencryptionprotectors.ManagedInstanceEncryptionProtectorsClient
	ManagedInstanceFailoverGroupsClient                *instancefailovergroups.InstanceFailoverGroupsClient
	ManagedInstanceKeysClient                          *managedinstancekeys.ManagedInstanceKeysClient
	ManagedInstanceStartStopSchedulesClient            *startstopmanagedinstanceschedules.StartStopManagedInstanceSchedulesClient

	options *common.ClientOptions
}

func NewClient(o *common.ClientOptions) (*Client, error) {
	managedDatabasesClient, err := manageddatabases.NewManagedDatabasesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Databases Client: %+v", err)
	}
	o.Configure(managedDatabasesClient.Client, o.Authorizers.ResourceManager)

	managedInstancesClient, err := managedinstances.NewManagedInstancesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Client: %+v", err)
	}
	o.Configure(managedInstancesClient.Client, o.Authorizers.ResourceManager)

	managedInstancesLongTermRetentionPoliciesClient, err := managedinstancelongtermretentionpolicies.NewManagedInstanceLongTermRetentionPoliciesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Long Term Retention Policies Client: %+v", err)
	}
	o.Configure(managedInstancesLongTermRetentionPoliciesClient.Client, o.Authorizers.ResourceManager)

	managedInstancesShortTermRetentionPoliciesClient, err := managedbackupshorttermretentionpolicies.NewManagedBackupShortTermRetentionPoliciesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Short Term Retention Policies Client: %+v", err)
	}
	o.Configure(managedInstancesShortTermRetentionPoliciesClient.Client, o.Authorizers.ResourceManager)

	managedInstancesAdministratorsClient, err := managedinstanceadministrators.NewManagedInstanceAdministratorsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Administrators Client: %+v", err)
	}
	o.Configure(managedInstancesAdministratorsClient.Client, o.Authorizers.ResourceManager)

	managedInstanceAzureADOnlyAuthenticationsClient, err := managedinstanceazureadonlyauthentications.NewManagedInstanceAzureADOnlyAuthenticationsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Azure ADOnly Authentications Client: %+v", err)
	}
	o.Configure(managedInstanceAzureADOnlyAuthenticationsClient.Client, o.Authorizers.ResourceManager)

	managedInstanceDistributedAvailabilityGroupsClient, err := distributedavailabilitygroups.NewDistributedAvailabilityGroupsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Distributed Availability Groups Client: %+v", err)
	}
	o.Configure(managedInstanceDistributedAvailabilityGroupsClient.Client, o.Authorizers.ResourceManager)

	managedInstanceEncryptionProtectorsClient, err := managedinstanceencryptionprotectors.NewManagedInstanceEncryptionProtectorsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Encryption Protectors Client: %+v", err)
	}
	o.Configure(managedInstanceEncryptionProtectorsClient.Client, o.Authorizers.ResourceManager)

	managedInstanceFailoverGroupsClient, err := instancefailovergroups.NewInstanceFailoverGroupsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Failover Groups Client: %+v", err)
	}
	o.Configure(managedInstanceFailoverGroupsClient.Client, o.Authorizers.ResourceManager)

	managedInstanceKeysClient, err := managedinstancekeys.NewManagedInstanceKeysClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Keys Client: %+v", err)
	}
	o.Configure(managedInstanceKeysClient.Client, o.Authorizers.ResourceManager)

	managedInstanceVulnerabilityAssessmentsClient, err := managedinstancevulnerabilityassessments.NewManagedInstanceVulnerabilityAssessmentsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Vulnerability Assessments Client: %+v", err)
	}
	o.Configure(managedInstanceVulnerabilityAssessmentsClient.Client, o.Authorizers.ResourceManager)

	managedInstanceServerSecurityAlertPoliciesClient, err := managedserversecurityalertpolicies.NewManagedServerSecurityAlertPoliciesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Server Security Alert Policies Client: %+v", err)
	}
	o.Configure(managedInstanceServerSecurityAlertPoliciesClient.Client, o.Authorizers.ResourceManager)

	managedInstanceStartStopSchedulesClient, err := startstopmanagedinstanceschedules.NewStartStopManagedInstanceSchedulesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Managed Instance Start Stop Schedules Client: %+v", err)
	}
	o.Configure(managedInstanceStartStopSchedulesClient.Client, o.Authorizers.ResourceManager)

	return &Client{
		ManagedDatabasesClient:                             managedDatabasesClient,
		ManagedInstanceAdministratorsClient:                managedInstancesAdministratorsClient,
		ManagedInstanceAzureADOnlyAuthenticationsClient:    managedInstanceAzureADOnlyAuthenticationsClient,
		ManagedInstanceDistributedAvailabilityGroupsClient: managedInstanceDistributedAvailabilityGroupsClient,
		ManagedInstanceEncryptionProtectorClient:           managedInstanceEncryptionProtectorsClient,
		ManagedInstanceFailoverGroupsClient:                managedInstanceFailoverGroupsClient,
		ManagedInstanceKeysClient:                          managedInstanceKeysClient,
		ManagedInstancesLongTermRetentionPoliciesClient:    managedInstancesLongTermRetentionPoliciesClient,
		ManagedInstanceServerSecurityAlertPoliciesClient:   managedInstanceServerSecurityAlertPoliciesClient,
		ManagedInstancesShortTermRetentionPoliciesClient:   managedInstancesShortTermRetentionPoliciesClient,
		ManagedInstanceVulnerabilityAssessmentsClient:      managedInstanceVulnerabilityAssessmentsClient,
		ManagedInstancesClient:                             managedInstancesClient,
		ManagedInstanceStartStopSchedulesClient:            managedInstanceStartStopSchedulesClient,

		options: o,
	}, nil
}

func (c Client) ManagedInstancesClientForSubscription(subscriptionID string) *sql.ManagedInstancesClient {
	// TODO: this method can be removed once this is moved to using `hashicorp/go-azure-sdk`
	managedInstancesClient := sql.NewManagedInstancesClientWithBaseURI(c.options.ResourceManagerEndpoint, subscriptionID)
	c.options.ConfigureClient(&managedInstancesClient.Client, c.options.ResourceManagerAuthorizer)
	return &managedInstancesClient
}
