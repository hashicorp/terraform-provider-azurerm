// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package consumption_budget_management_group

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/consumption/2019-10-01/budgets"
	sdkEnv "github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk/sdktest"
	consumptionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/consumption/client"
	"golang.org/x/oauth2"
)

const testManagementGroupId = "/providers/Microsoft.Management/managementGroups/acctestGroup"

var testBudgetID = budgets.NewScopedBudgetID(testManagementGroupId, "acctestbudget").ID()

type testClientProvider struct {
	sdktest.ClientProvider
	consumption *consumptionclient.Client
}

func (p testClientProvider) ConsumptionClient() *consumptionclient.Client {
	return p.consumption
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

// budgetAPI answers the budget endpoints from a per-method script. Each call consumes the next scripted
// apiResponse for its method; once a script is exhausted the last apiResponse is repeated.
type budgetAPI struct {
	put []apiResponse
	get []apiResponse

	putCalls int
	getCalls int
}

type apiResponse struct {
	status int
	body   string
}

func notFound() apiResponse {
	return apiResponse{
		status: http.StatusNotFound,
		body:   `{"error":{"code":"NotFound","message":"No Management Group/Subscription were found for managementGroupId acctestGroup"}}`,
	}
}

func created() apiResponse {
	return apiResponse{
		status: http.StatusCreated,
		body:   `{"id":"` + testBudgetID + `","name":"acctestbudget"}`,
	}
}

func ok() apiResponse {
	return apiResponse{
		status: http.StatusOK,
		body:   `{"id":"` + testBudgetID + `","name":"acctestbudget"}`,
	}
}

func badRequest() apiResponse {
	return apiResponse{
		status: http.StatusBadRequest,
		body:   `{"error":{"code":"BadRequest","message":"The budget is invalid"}}`,
	}
}

func (a *budgetAPI) roundTrip(req *http.Request) (*http.Response, error) {
	var script *[]apiResponse
	var calls *int
	switch req.Method {
	case http.MethodPut:
		script, calls = &a.put, &a.putCalls
	case http.MethodGet:
		script, calls = &a.get, &a.getCalls
	default:
		return nil, fmt.Errorf("unexpected %s request to %s", req.Method, req.URL)
	}

	index := *calls
	if index >= len(*script) {
		index = len(*script) - 1
	}
	*calls++
	r := (*script)[index]

	return &http.Response{
		StatusCode: r.status,
		Status:     fmt.Sprintf("%d %s", r.status, http.StatusText(r.status)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(r.body)),
		Request:    req,
	}, nil
}

func newBudgetAPI(t *testing.T, api *budgetAPI) testClientProvider {
	t.Helper()

	client, err := budgets.NewBudgetsClientWithBaseURI(sdkEnv.ResourceManagerAPI("https://management.azure.com"))
	if err != nil {
		t.Fatalf("building budgets client: %+v", err)
	}
	client.Client.SetTransport(roundTripperFunc(api.roundTrip))
	client.Client.SetAuthorizer(stubAuthorizer{})

	return testClientProvider{
		consumption: &consumptionclient.Client{BudgetsClient: client},
	}
}

func newCreateMetaData(t *testing.T, provider sdk.ClientProvider) sdk.ResourceMetaData {
	t.Helper()

	wrapper := sdk.NewResourceWrapper(Resource{})
	resource, err := wrapper.Resource()
	if err != nil {
		t.Fatalf("building resource: %+v", err)
	}

	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"name":                "acctestbudget",
		"management_group_id": testManagementGroupId,
		"amount":              1000,
		"time_grain":          "Monthly",
		"time_period": []interface{}{
			map[string]interface{}{"start_date": "2026-01-01T00:00:00Z", "end_date": "2027-01-01T00:00:00Z"},
		},
		"notification": []interface{}{
			map[string]interface{}{
				"enabled":        true,
				"threshold":      90,
				"threshold_type": "Actual",
				"operator":       "EqualTo",
				"contact_emails": []interface{}{"foo@example.com"},
			},
		},
	})
	diff, err := resource.Diff(context.Background(), nil, config, provider)
	if err != nil {
		t.Fatalf("building create diff: %+v", err)
	}
	attributes, err := diff.Apply(nil, resource.CoreConfigSchema())
	if err != nil {
		t.Fatalf("building create state: %+v", err)
	}
	metaData := sdk.NewResourceMetaData(provider, Resource{})
	metaData.ResourceData = resource.Data(&terraform.InstanceState{Attributes: attributes, ID: ""})

	return metaData
}

func runCreate(t *testing.T, api *budgetAPI, ctx context.Context) (sdk.ResourceMetaData, error) {
	t.Helper()

	// keep the retries fast; the poller honours this rather than its 10s interval
	t.Setenv("GO_AZURE_SDK_SKIP_POLLING_DELAY", "true")
	originalInterval, originalAttempts := managementGroupCreateRetryInterval, managementGroupCreateRetryAttempts
	managementGroupCreateRetryInterval, managementGroupCreateRetryAttempts = time.Millisecond, 3
	t.Cleanup(func() {
		managementGroupCreateRetryInterval, managementGroupCreateRetryAttempts = originalInterval, originalAttempts
	})

	metaData := newCreateMetaData(t, newBudgetAPI(t, api))
	err := Resource{}.Create().Func(ctx, metaData)
	return metaData, err
}

func TestCreateRetriesNotFoundOnPut(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// the presence check finds nothing, the PUT is 404 twice (the management group was just created), then succeeds
	api := &budgetAPI{
		get: []apiResponse{notFound(), ok()},
		put: []apiResponse{notFound(), notFound(), created()},
	}

	metaData, err := runCreate(t, api, ctx)
	if err != nil {
		t.Fatalf("expected create to succeed, got: %+v", err)
	}
	if api.putCalls != 3 {
		t.Fatalf("expected 3 PUT calls, got %d", api.putCalls)
	}
	if actual := metaData.ResourceData.Id(); actual != testBudgetID {
		t.Fatalf("expected ID %q, got %q", testBudgetID, actual)
	}
}

func TestCreatePutNotFoundIsNotRetriedForOtherErrors(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	api := &budgetAPI{
		get: []apiResponse{notFound()},
		put: []apiResponse{badRequest()},
	}

	_, err := runCreate(t, api, ctx)
	if err == nil {
		t.Fatal("expected create to fail, got nil error")
	}
	if !strings.Contains(err.Error(), "The budget is invalid") {
		t.Fatalf("expected the API error to be surfaced, got: %+v", err)
	}
	if api.putCalls != 1 {
		t.Fatalf("expected 1 PUT call, got %d", api.putCalls)
	}
}

func TestCreatePutNotFoundFailsAfterRetryBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	api := &budgetAPI{
		get: []apiResponse{notFound()},
		put: []apiResponse{notFound()},
	}

	_, err := runCreate(t, api, ctx)
	if err == nil {
		t.Fatal("expected create to fail, got nil error")
	}
	if !strings.Contains(err.Error(), "creating Scoped Budget") || !strings.Contains(err.Error(), "No Management Group/Subscription were found") {
		t.Fatalf("expected a creation error naming the budget and the API message, got: %+v", err)
	}
	if api.putCalls != 3 {
		t.Fatalf("expected the retry budget of 3 PUT calls, got %d", api.putCalls)
	}
}

func TestCreatePutNotFoundStopsOnContextTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	api := &budgetAPI{
		get: []apiResponse{notFound()},
		put: []apiResponse{notFound()},
	}

	// a long retry interval means only the context can end the waiting
	originalInterval := managementGroupCreateRetryInterval
	managementGroupCreateRetryInterval = time.Hour
	t.Cleanup(func() { managementGroupCreateRetryInterval = originalInterval })

	metaData := newCreateMetaData(t, newBudgetAPI(t, api))
	err := Resource{}.Create().Func(ctx, metaData)
	if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("expected the context deadline to stop the retries, got: %+v", err)
	}
	if api.putCalls != 1 {
		t.Fatalf("expected 1 PUT call, got %d", api.putCalls)
	}
}

func TestCreateWaitsForBudgetToBeReadable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// the PUT succeeds but the budget is 404 on the first two reads
	api := &budgetAPI{
		get: []apiResponse{notFound(), notFound(), notFound(), ok()},
		put: []apiResponse{created()},
	}

	metaData, err := runCreate(t, api, ctx)
	if err != nil {
		t.Fatalf("expected create to succeed, got: %+v", err)
	}
	if api.getCalls != 4 {
		t.Fatalf("expected 4 GET calls, got %d", api.getCalls)
	}
	if actual := metaData.ResourceData.Id(); actual != testBudgetID {
		t.Fatalf("expected ID %q, got %q", testBudgetID, actual)
	}
}

func TestCreateFailsWhenBudgetNeverBecomesReadable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	api := &budgetAPI{
		get: []apiResponse{notFound()},
		put: []apiResponse{created()},
	}

	_, err := runCreate(t, api, ctx)
	if err == nil {
		t.Fatal("expected create to fail, got nil error")
	}
	if !strings.Contains(err.Error(), "waiting for Scoped Budget") || !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("expected a wait error once the context deadline passed, got: %+v", err)
	}
	if api.putCalls != 1 {
		t.Fatalf("expected 1 PUT call, got %d", api.putCalls)
	}
	if api.getCalls < 2 {
		t.Fatalf("expected the read to be retried, got %d GET calls", api.getCalls)
	}
}
