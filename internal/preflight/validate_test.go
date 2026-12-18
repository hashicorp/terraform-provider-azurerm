// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package preflight_test

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2022-06-01/policyassignments"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2023-07-01/resourcegroups"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/preflight"
	preflightclient "github.com/hashicorp/terraform-provider-azurerm/internal/preflight/client"
	preflightsdk "github.com/hashicorp/terraform-provider-azurerm/internal/preflight/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/preflight/testdata"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk/sdktest"
	policyclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/client"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"golang.org/x/oauth2"
)

// Built-in policy definitions
const appServiceAppsShouldUseASKUThatSupportsPrivateLink = "/providers/Microsoft.Authorization/policyDefinitions/546fe8d2-368d-4029-a418-6af48a7f61e5"

func TestAccPreflight_validateResource(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skipf("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	p := provider.AzureProvider()
	d := p.Configure(ctx, terraform.NewResourceConfigRaw(nil))
	if d.HasError() {
		t.Fatalf("diags had error!")
	}
	client := p.Meta().(sdk.ClientProvider)
	skuPolicyResourceGroup := fmt.Sprintf("acctestRG-preflight-%d", time.Now().UnixNano())

	cases := []struct {
		Name          string
		Location      string
		ID            resourceids.ResourceId
		APIVersion    string
		RequestBody   any
		ExpectError   bool
		ErrorContains string
		BeforeTest    func(*testing.T)
	}{
		{
			Name:        "valid_webapp",
			Location:    "northeurope",
			ID:          pointer.To(commonids.NewAppServiceID(account.From(client).SubscriptionId, "testResourceGroup", "testSiteName")),
			APIVersion:  "2024-11-01",
			RequestBody: testdata.WebAppExample(account.From(client).SubscriptionId),
			ExpectError: false,
		},
		{
			Name:        "valid_vnet",
			Location:    "northeurope",
			ID:          pointer.To(commonids.NewVirtualNetworkID(account.From(client).SubscriptionId, "testResourceGroup", "testVirtualValid")),
			APIVersion:  "2024-01-01",
			RequestBody: testdata.VirtualNetworkExample(),
			ExpectError: false,
		},
		{
			Name:        "invalid_vnet_missing_required_property",
			Location:    "northeurope",
			ID:          pointer.To(commonids.NewVirtualNetworkID(account.From(client).SubscriptionId, "testResourceGroup", "testVirtualValid")),
			APIVersion:  "2024-01-01",
			RequestBody: testdata.VirtualNetworkExampleMissingRequiredProperty(),
			ExpectError: true,
		},
		{
			Name:        "service_plan_p0v4_allowed_by_private_link_sku_policy",
			Location:    "westus2",
			ID:          pointer.To(commonids.NewAppServicePlanID(account.From(client).SubscriptionId, skuPolicyResourceGroup, "preflight-p0v4")),
			APIVersion:  "2023-12-01",
			RequestBody: testdata.AppServicePlanP0V4Example(),
			ExpectError: false,
			BeforeTest: func(t *testing.T) {
				groupID := setupResourceGroup(t, client, skuPolicyResourceGroup, "westus2")
				assignPolicy(t, client, groupID, appServiceAppsShouldUseASKUThatSupportsPrivateLink, fmt.Sprintf("preflight-sku-%d", time.Now().UnixNano()), nil)
			},
		},
		{
			Name:          "service_plan_f1_denied_by_private_link_sku_policy",
			Location:      "westus2",
			ID:            pointer.To(commonids.NewAppServicePlanID(account.From(client).SubscriptionId, skuPolicyResourceGroup, "preflight-f1")),
			APIVersion:    "2023-12-01",
			RequestBody:   testdata.AppServicePlanF1Example(),
			ExpectError:   true,
			ErrorContains: appServiceAppsShouldUseASKUThatSupportsPrivateLink,
			BeforeTest: func(t *testing.T) {
				groupID := setupResourceGroup(t, client, skuPolicyResourceGroup, "westus2")
				assignPolicy(t, client, groupID, appServiceAppsShouldUseASKUThatSupportsPrivateLink, fmt.Sprintf("preflight-sku-%d", time.Now().UnixNano()), nil)
			},
		},
	}

	metadata := sdk.ResourceMetaData{
		Client: client,
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.BeforeTest != nil {
				tc.BeforeTest(t)
			}
			testCtx, testCancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer testCancel()
			request, err := preflight.NewValidationRequest(pointer.To(tc.Location), tc.ID, tc.APIVersion, tc.RequestBody)
			if err != nil {
				t.Fatalf("building validation request: %s", err)
			}

			err = request.ValidateResource(testCtx, metadata)
			if err != nil && !tc.ExpectError {
				t.Fatalf("expected no error, got: %s", err)
			}
			if err == nil && tc.ExpectError {
				t.Fatalf("expected an error but got none")
			}
			if err != nil && tc.ErrorContains != "" && !strings.Contains(err.Error(), tc.ErrorContains) {
				t.Fatalf("expected error containing %q, got: %s", tc.ErrorContains, err)
			}
		})
	}
}

func setupResourceGroup(t *testing.T, client sdk.ClientProvider, resourceGroupName, location string) commonids.ResourceGroupId {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	groupID := commonids.NewResourceGroupID(account.From(client).SubscriptionId, resourceGroupName)
	existing, err := resourceclient.From(client).ResourceGroupsClient.Get(ctx, groupID)
	if err == nil {
		return groupID
	}
	if !response.WasNotFound(existing.HttpResponse) {
		t.Fatalf("checking resource group: %s", err)
	}
	if _, err := resourceclient.From(client).ResourceGroupsClient.CreateOrUpdate(ctx, groupID, resourcegroups.ResourceGroup{Location: location}); err != nil {
		t.Fatalf("creating resource group: %s", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := resourceclient.From(client).ResourceGroupsClient.DeleteThenPoll(ctx, groupID, resourcegroups.DefaultDeleteOperationOptions()); err != nil {
			t.Errorf("deleting test resource group: %s", err)
		}
	})
	return groupID
}

func assignPolicy(t *testing.T, client sdk.ClientProvider, groupID commonids.ResourceGroupId, policyDefinitionID, assignmentName string, parameters map[string]policyassignments.ParameterValuesValue) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	assignmentID := policyassignments.NewScopedPolicyAssignmentID(groupID.ID(), assignmentName)
	assignmentParameters := map[string]policyassignments.ParameterValuesValue{
		"effect": {Value: pointer.To[any]("Deny")},
	}
	maps.Copy(assignmentParameters, parameters)
	assignment := policyassignments.PolicyAssignment{
		Properties: &policyassignments.PolicyAssignmentProperties{
			PolicyDefinitionId: pointer.To(policyDefinitionID),
			Scope:              pointer.To(assignmentID.Scope),
			EnforcementMode:    pointer.To(policyassignments.EnforcementModeDefault),
			Parameters:         pointer.To(assignmentParameters),
		},
	}
	if _, err := policyclient.From(client).AssignmentsClient.Create(ctx, assignmentID, assignment); err != nil {
		t.Fatalf("creating policy assignment: %s", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if resp, err := policyclient.From(client).AssignmentsClient.Delete(ctx, assignmentID); err != nil && !response.WasNotFound(resp.HttpResponse) {
			t.Errorf("deleting policy assignment: %s", err)
		}
	})
}

// preflightMeta is what this test hands to the validation: the shared stand-in, plus the preflight client the validation asks for.
type preflightMeta struct {
	sdktest.ClientProvider

	preflight *preflightclient.Client
}

func (m preflightMeta) PreflightClient() *preflightclient.Client {
	return m.preflight
}

type stubAuthorizer struct{}

func (stubAuthorizer) Token(_ context.Context, _ *http.Request) (*oauth2.Token, error) {
	return &oauth2.Token{
		AccessToken: "test-token",
		TokenType:   "Bearer",
		Expiry:      time.Now().Add(time.Hour),
	}, nil
}

func (stubAuthorizer) AuxiliaryTokens(_ context.Context, _ *http.Request) ([]*oauth2.Token, error) {
	return nil, nil
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type trackingReadCloser struct {
	io.Reader
	closed *bool
}

func (t *trackingReadCloser) Close() error {
	*t.closed = true
	return nil
}

func TestValidateResource_extractsErrorBody(t *testing.T) {
	originalBodyClosed := false
	transport := roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		bodyJSON := `{
			"error": {
				"code": "InvalidResourceLocation",
				"message": "The resource location 'invalidregion' is not valid.",
				"details": [
					{
						"code": "InvalidLocationDetail",
						"target": "location",
						"message": "Location 'invalidregion' is not supported for this resource type."
					}
				]
			}
		}`
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Status:     "400 Bad Request",
			Header: http.Header{
				"Content-Type": []string{"application/json"},
			},
			Body: &trackingReadCloser{
				Reader: strings.NewReader(bodyJSON),
				closed: &originalBodyClosed,
			},
			Request: req,
		}, nil
	})

	preflightClient, err := preflightsdk.NewResourceValidationClientClientWithBaseURI(environments.ResourceManagerAPI("https://management.azure.com"))
	if err != nil {
		t.Fatalf("building preflight client: %+v", err)
	}
	preflightClient.Client.SetTransport(transport)
	preflightClient.Client.SetAuthorizer(stubAuthorizer{})

	metadata := sdk.ResourceMetaData{
		Client: preflightMeta{
			preflight: &preflightclient.Client{
				PreflightClient: preflightClient,
			},
		},
	}

	id := pointer.To(commonids.NewVirtualNetworkID("00000000-0000-0000-0000-000000000000", "testResourceGroup", "testVnet"))
	request, err := preflight.NewValidationRequest(pointer.To("westeurope"), id, "2024-01-01", map[string]any{})
	if err != nil {
		t.Fatalf("building validation request: %+v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err = request.ValidateResource(ctx, metadata)
	if err == nil {
		t.Fatalf("expected error from ValidateResource, got nil")
	}
	if !originalBodyClosed {
		t.Fatalf("expected underlying HTTP response body to be drained and closed by Execute()")
	}

	expectedSubstrings := []string{
		"InvalidResourceLocation",
		"The resource location 'invalidregion' is not valid.",
		"location: Location 'invalidregion' is not supported for this resource type.",
	}
	for _, want := range expectedSubstrings {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected error %q to contain %q", err.Error(), want)
		}
	}
}
