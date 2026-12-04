# Guide: New Resource

This guide covers adding a new Resource to a Service Package, see [adding a New Service Package](guide-new-service-package.md) if the Service Package doesn't exist yet.

### Related Topics

* [Acceptance Testing](reference-acceptance-testing.md)
* [Our Recommendations for opening a Pull Request](guide-opening-a-pr.md)

### Stages

At this point in time the AzureRM Provider supports both Typed and Untyped Resources - more information can be found [in the High Level Overview](high-level-overview.md).

This guide covers adding a new Typed Resource, which makes uses the Typed SDK within this repository, which requires the following steps:

1. Ensure all the dependencies are installed (see [Building the Provider](building-the-provider.md)).
2. Add an SDK Client (if required).
3. Define the Resource ID.
4. Scaffold an empty/new Resource.
5. Add Resource Identity (**required**).
6. Add a List Resource (**required**).
7. Register the new Resource.
8. Add Acceptance Test(s) for this Resource.
9. Run the Acceptance Test(s).
10. Add Documentation for this Resource.
11. Send the Pull Request.

> **Note:** Every new resource needs Resource Identity and a List Resource, and CI checks for the list file. If the API has no list operation, say so in the PR and a maintainer will add the `list-not-supported` label.

We'll go through each of those steps in turn, presuming that we're creating a Resource for a Resource Group.

### Step 1: Ensure the Tools are installed

See [Building the Provider](building-the-provider.md).

### Step 2: Add an SDK Client (if required)

This section covers how to add and configure the SDK Client.

Determining which SDK Client you should be using is a little complicated unfortunately.

The Client for the Service Package can be found in `./internal/services/{name}/client/client.go` - and we can add an instance of the SDK Client we want to use (here `resourcegroups.ResourceGroupsClient`) and configure it (adding credentials etc):

```go
package client

import (
    "fmt"

    "github.com/hashicorp/go-azure-sdk/resource-manager/resources/2023-07-01/resourcegroups"
    "github.com/hashicorp/terraform-provider-azurerm/internal/common"
)

type Client struct {
    ResourceGroupsClient *resourcegroups.ResourceGroupsClient
}

func NewClient(o *common.ClientOptions) (*Client, error) {
    resourceGroupsClient, err := resourcegroups.NewResourceGroupsClientWithBaseURI(o.Environment.ResourceManager)
    if err != nil {
        return nil, fmt.Errorf("building Resource Groups Client: %+v", err)
    }
    o.Configure(resourceGroupsClient.Client, o.Authorizer.ResourceManager)

    // ...

    return &Client{
        ResourceGroupsClient: resourceGroupsClient,
    }, nil
}
```

Things worth noting here:

- The call to `o.Configure` configures the authorization token which should be used for this SDK Client - in most cases `ResourceManager` is the authorizer you want to use.

At this point, this SDK Client will be usable within the Resource via the generated `From` helper in the service's `client` package (aliased as `{service}client` to avoid shadowing the local `client` variable):

```go
client := {service}client.From(metadata.Client).{ClientField}
```

For example, in this case:

```go
client := resourceclient.From(metadata.Client).ResourceGroupsClient
```

### Step 3: Define the Resource ID

Every resource is tracked by its Azure Resource ID, both in Terraform state and when calling the API. Most IDs come from the go-azure-sdk package for the service. The ones shared across services, such as resource groups, subnets and user assigned identities, come from `commonids`. A Resource Group uses `commonids.ResourceGroupId`, which gives us `NewResourceGroupID`, `ParseResourceGroupID` and `ValidateResourceGroupID`.

See [Resource IDs](guide-resource-ids.md) for the details.

### Step 4: Scaffold an empty/new Resource

Since we're creating a Resource for a Resource Group, which is a part of the Resources API - we'll want to create a new resource package under `./internal/services/resource/resources/resource_group_example/`.

In this case, we'll start with `resource.go` (splitting `r_schema.go`, `r_models.go`, `r_create.go`, `r_read.go`, `r_update.go`, `r_delete.go`, and `resource_test.go` as the resource grows):

> **Note:** We'd normally name this package `resource_group` - but there's an existing Resource for Resource Groups, so we're appending `example` to the name throughout this guide.

```go
package resource_group_example

import "github.com/hashicorp/terraform-provider-azurerm/internal/sdk"

var _ sdk.Resource = ResourceGroupExampleResource{}

type ResourceGroupExampleResource struct {}
```

> **Note:** Your editor may show a suggestion to implement the methods defined in `sdk.Resource` for the `ResourceGroupExampleResource` struct - we'd recommend holding off the first time around to explain each of the methods.

In this case the interface `sdk.Resource` defines all of the methods required for a Resource which the newly created struct for the Resource Group Resource need to implement, which are:

```go
type Resource interface {
    Arguments() map[string]*schema.Schema
    Attributes() map[string]*schema.Schema
    ModelObject() any
    ResourceType() string
    Create() ResourceFunc
    Read() ResourceFunc
    Delete() ResourceFunc
    IDValidationFunc() pluginsdk.SchemaValidateFunc
}
```

To go through these in turn:

* `Arguments` returns a list of schema fields which are user-specifiable - either Required or Optional.
* `Attributes` returns a list of schema fields which are Computed (read-only).
* `ModelObject` returns a reference to a Go struct which is used as the Model for this Resource (this can also return `nil` if there's no model).
* `ResourceType` returns the name of this resource within the Provider (for example `azurerm_resource_group_example`).
* `Create` returns a function defining both the Timeout and the Create function (which creates this Resource Group using the Azure API) for this Resource.
* `Read` returns a function defining both the Timeout and the Read function (which retrieves information from the Azure API) for this Resource.
* `Delete` returns a function defining both the Timeout and the Delete function (which deletes this Resource Group using the Azure API) for this Resource.
* `IDValidationFunc` returns a function which validates the Resource ID provided during `terraform import` to ensure it matches what we expect for this Resource.

```go
type ResourceGroupExampleResourceModel struct {
    Name     string            `tfschema:"name"`
    Location string            `tfschema:"location"`
    Tags     map[string]string `tfschema:"tags"`
}

func (ResourceGroupExampleResource) Arguments() map[string]*pluginsdk.Schema {
    return map[string]*pluginsdk.Schema{
        "name": {
            Type:         pluginsdk.TypeString,
            Required:     true,
            ValidateFunc: validation.StringIsNotEmpty,
        },

        "location": commonschema.Location(),

        "tags": commonschema.Tags(),
    }
}

func (ResourceGroupExampleResource) Attributes() map[string]*pluginsdk.Schema {
    return map[string]*pluginsdk.Schema{}
}

func (ResourceGroupExampleResource) ModelObject() any {
    return &ResourceGroupExampleResourceModel{}
}

func (ResourceGroupExampleResource) ResourceType() string {
    return "azurerm_resource_group_example"
}
```

> In this case we're using the resource type `azurerm_resource_group_example` as [an existing Resource for `azurerm_resource_group` exists](https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/resources/resource_group) and the names need to be unique.

These functions define a Resource called `azurerm_resource_group_example`, which has two Required arguments (`name` and `location`) and one Optional argument (`tags`). We'll come back to `ModelObject` later.

Schema fields should be ordered as follows:

1. Any fields that make up the resource's ID, with the last user specified segment (usually the resource's name) first. (e.g. `name` then `resource_group_name`, or `name` then `parent_resource_id`)
2. The `location` field.
3. Required fields, sorted alphabetically.
4. Optional fields, sorted alphabetically. (The `tags` field is a special case and must always be listed last even though it's an `optional` field.)
5. Computed fields, sorted alphabetically. (Although in a typed resource these are always added within the `Attributes` method)

> **Note:** This ordering applies to both `typed` and `untyped` resources; typed implementations still need their documentation to follow this sequence even if the schema wiring differs.

---

Let's start by implementing the Create function:

```go
func (r ResourceGroupExampleResource) Create() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        // the Timeout is how long Terraform should wait for this function to run before returning an error
        // whilst 30 minutes may initially seem excessive, we set this as a default to account for rate
        // limiting - but having this here means that users can override this in their config as necessary
        Timeout: 30 * time.Minute,

        // the Func returns a function which retrieves the current state of the Resource Group into the state
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient

            // retrieve the Name for this Resource Group from the Terraform Config
            // and then create a Resource ID for this Resource Group
            // using the Subscription ID & name
            subscriptionId := account.From(metadata.Client).SubscriptionId

            var config ResourceGroupExampleResourceModel
            if err := metadata.Decode(&config); err != nil {
                return fmt.Errorf("decoding: %+v", err)
            }
            id := commonids.NewResourceGroupID(subscriptionId, config.Name)

            // then we want to check for the presence of an existing resource with the resource's ID
            // this is because the Azure API uses the `name` as a unique identifier and Upserts
            // so we don't want to unintentionally adopt this resource by using the same name
            // unless the user has opted into doing so by setting the `skip_import_check_on_create_and_allow_overwriting_existing_resources` flag
            if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
                existing, err := client.Get(ctx, id)
                if err != nil && !response.WasNotFound(existing.HttpResponse) {
                    return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
                }
                if !response.WasNotFound(existing.HttpResponse) {
                    return metadata.ResourceRequiresImport(r.ResourceType(), id)
                }
            }

            // create the Resource Group
            param := resourcegroups.ResourceGroup{
                Location: location.Normalize(config.Location),
                Tags:     pointer.To(config.Tags),
            }

            // For synchronous operations (as indicated by the lack of a `{Operation}ThenPoll` method in the SDK)
            if _, err := client.CreateOrUpdate(ctx, id, param); err != nil {
                return fmt.Errorf("creating %s: %+v", id, err)
            }

            // For asynchronous operations, use the `{Operation}CallbackThenPoll` method, this allows users to opt in to setting
            // the Resource ID before polling the asynchronous operation for completion using the `persist_id_on_create_before_polling_for_completion` feature.
            // if _, err := client.CreateOrUpdateCallbackThenPoll(ctx, id, param, metadata.SetIDCallback(&id)) {
            //    return fmt.Errorf("creating %s: %+v", id, err)
            // }

            // set the Resource ID, meaning that we track this resource
            metadata.SetID(id)
            return nil
        },
    }
}
```

Use the PUT API (`CreateOrUpdateThenPoll` or similar) for updates whenever one exists: get the existing resource, apply the changed fields, and send it all back. A PATCH cannot clear a field a user has removed from their configuration, so it is only for APIs with no PUT. See [best practices](best-practices.md#updates-should-default-to-the-put-method) for the reasoning.

Let's implement the Update function:

```go
func (r ResourceGroupExampleResource) Update() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        // the Timeout is how long Terraform should wait for this function to run before returning an error
        // whilst 30 minutes may initially seem excessive, we set this as a default to account for rate
        // limiting - but having this here means that users can override this in their config as necessary
        Timeout: 30 * time.Minute,

        // the Func returns a function which retrieves the current state of the Resource Group into the state
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient

            // parse the existing Resource ID from the State
            id, err := commonids.ParseResourceGroupID(metadata.ResourceData.Id())
            if err != nil {
                return err
            }

            var config ResourceGroupExampleResourceModel
            if err := metadata.Decode(&config); err != nil {
                return fmt.Errorf("decoding: %+v", err)
            }
            // update the Resource Group
            // NOTE: Most resources are more complex than a Resource Group, and we recommend retrieving the existing Resource from the
            // API and then conditionally updating it when fields in the config have been updated, which
            // can be determined by using `metadata.ResourceData.HasChange` - for example:
            //
            //   existing, err := client.Get(ctx, *id)
            //   if err != nil {
            //     return fmt.Errorf("retrieving %s: %+v", *id, err)
            //   }
            //
            // Although the SDK will catch and error in cases where Model is nil we should still check for
            // a non-nil Model and nested Properties object to prevent panics
            //   if existing.Model == nil {
            //      return fmt.Errorf("retrieving %s: `model` was nil", id)
            //   }
            //   if existing.Model.Properties == nil {
            //      return fmt.Errorf("retrieving %s: `properties` was nil", id)
            //   }
            //
            //   if metadata.ResourceData.HasChange("tags") {
            //     existing.Model.Properties.Tags = tags.Expand(config.Tags)
            //   }
            //
            // doing so allows users to take advantage of Terraform's `ignore_changes` functionality.
            //
            // However since a Resource Group only has one field which is updatable (tags) we'll only
            // enter the update function if `tags` has been updated.
            param := resourcegroups.ResourceGroup{
                Location: location.Normalize(config.Location),
                Tags:     pointer.To(config.Tags),
            }
            if _, err := client.CreateOrUpdate(ctx, *id, param); err != nil {
                return fmt.Errorf("updating %s: %+v", id, err)
            }

            return nil
        },
    }
}
```

If an API supports an LRO (Long Running Operation), use the `{Operation}ThenPoll` variant so the provider waits for the operation to complete before returning.

---

Next up, let's implement the Read function - which retrieves the information about the Resource Group from Azure:

```go
func (ResourceGroupExampleResource) Read() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        // the Timeout is how long Terraform should wait for this function to run before returning an error
        // whilst 5 minutes may initially seem excessive, we set this as a default to account for rate
        // limiting - but having this here means that users can override this in their config as necessary
        Timeout: 5 * time.Minute,

        // the Func returns a function which looks up the state of the Resource Group and sets it into the state
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient

            // parse the Resource Group ID from the `id` field
            id, err := commonids.ParseResourceGroupID(metadata.ResourceData.Id())
            if err != nil {
                return err
            }

            // then retrieve the Resource Group by its ID
            resp, err := client.Get(ctx, *id)
            if err != nil {
                // if the Resource Group doesn't exist (e.g. we get a 404 Not Found)
                // since this is a Resource (e.g. we created it/it was imported into the state)
                // it previously existed - so we must mark this as "gone" for Terraform
                if response.WasNotFound(resp.HttpResponse) {
                    return metadata.MarkAsGone(id)
                }

                // otherwise it's a genuine error (auth/api error etc) so raise it
                // there should be enough context for the user to interpret the error
                // or raise a bug report if there's something we should handle
                return fmt.Errorf("retrieving %s: %+v", id, err)
            }

            // at this point we can set information about this Resource Group into the State
            // identifier fields such as the name, resource group name to name a few need to be sourced
            // from the Resource ID instead of the API response
            state := ResourceGroupExampleResourceModel{
                Name: id.ResourceGroupName,
            }

            // the SDK will return a Model as well as a nested Properties object for the resource
            // for readability and consistency we assign the Model to a variable and nil check as shown below.
            // since the SDK accounts for responses where the Model is nil we do not need to throw an error if
            // the Model is nil since this will be caught earlier on. We still nil check to prevent the provider from
            // crashing.
            if model := resp.Model; model != nil {
                // the Location field is a little different - and we have a normalization
                // function for this.

                // whilst this may seem like a weird thing to call out in an example, because these two fields
                // are present on the majority of resources, we hope it explains why they're a little different

                // in this case the Location can be returned in various different forms, for example
                // "West Europe", "WestEurope" or "westeurope" - as such we normalize these into a
                // lower-cased singular word with no spaces (e.g. "westeurope") so this is consistent
                // for users
                state.Location = location.Normalize(model.Location)
                state.Tags = pointer.From(model.Tags)
                if props := model.Properties; props != nil {
                    // if there are properties to set into state do that here
                }
            }
            return metadata.Encode(&state)
        },
    }
}
```

---

Next we can add the Delete function:

```go
func (ResourceGroupExampleResource) Delete() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        // the Timeout is how long Terraform should wait for this function to run before returning an error
        // whilst 30 minutes may initially seem excessive, it can take a while to delete the nested items
        // particularly if we're rate-limited - but users can override this in their config as necessary
        Timeout: 30 * time.Minute,

        // the Func returns a function which deletes the Resource Group
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient

            id, err := commonids.ParseResourceGroupID(metadata.ResourceData.Id())
            if err != nil {
                return err
            }

            // trigger the deletion of the Resource Group
            // Delete calls that require request options can be populated by the `DefaultDeleteOperationOptions()`
            // method in the SDK
            if err := client.DeleteThenPoll(ctx, *id, resourcegroups.DefaultDeleteOperationOptions()); err != nil {
                return fmt.Errorf("deleting %s: %+v", *id, err)
            }
            return nil
        },
    }
}
```

---

Finally we can add the `IDValidationFunc` function:

```go
func (ResourceGroupExampleResource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
    return commonids.ValidateResourceGroupID
}
```

---

At this point the finished Resource should look like (including imports):

```go
package resource

import (
    "context"
    "fmt"
    "time"

    "github.com/hashicorp/go-azure-helpers/lang/pointer"
    "github.com/hashicorp/go-azure-helpers/lang/response"
    "github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
    "github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
    "github.com/hashicorp/go-azure-helpers/resourcemanager/location"
    "github.com/hashicorp/go-azure-sdk/resource-manager/resources/2023-07-01/resourcegroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
    "github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var _ sdk.Resource = ResourceGroupExampleResource{}

type ResourceGroupExampleResource struct{}

type ResourceGroupExampleResourceModel struct {
    Name     string            `tfschema:"name"`
    Location string            `tfschema:"location"`
    Tags     map[string]string `tfschema:"tags"`
}

func (ResourceGroupExampleResource) Arguments() map[string]*pluginsdk.Schema {
    return map[string]*pluginsdk.Schema{
        "name": {
            Type:         pluginsdk.TypeString,
            Required:     true,
            ValidateFunc: validation.StringIsNotEmpty,
        },

        "location": commonschema.Location(),

        "tags": commonschema.Tags(),
    }
}

func (ResourceGroupExampleResource) Attributes() map[string]*pluginsdk.Schema {
    return map[string]*pluginsdk.Schema{}
}

func (ResourceGroupExampleResource) ModelObject() any {
    return &ResourceGroupExampleResourceModel{}
}

func (ResourceGroupExampleResource) ResourceType() string {
    return "azurerm_resource_group_example"
}

func (r ResourceGroupExampleResource) Create() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        Timeout: 30 * time.Minute,
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient
            subscriptionId := account.From(metadata.Client).SubscriptionId

            var config ResourceGroupExampleResourceModel
            if err := metadata.Decode(&config); err != nil {
                return fmt.Errorf("decoding: %+v", err)
            }
            id := commonids.NewResourceGroupID(subscriptionId, config.Name)

            existing, err := client.Get(ctx, id)
            if err != nil && !response.WasNotFound(existing.HttpResponse) {
                return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
            }
            if !response.WasNotFound(existing.HttpResponse) {
                return metadata.ResourceRequiresImport(r.ResourceType(), id)
            }

            param := resourcegroups.ResourceGroup{
                Location: location.Normalize(config.Location),
                Tags:     pointer.To(config.Tags),
            }
            if _, err := client.CreateOrUpdate(ctx, id, param); err != nil {
                return fmt.Errorf("creating %s: %+v", id, err)
            }

            metadata.SetID(id)
            return nil
        },
    }
}

func (r ResourceGroupExampleResource) Update() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        Timeout: 30 * time.Minute,
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient

            id, err := commonids.ParseResourceGroupID(metadata.ResourceData.Id())
            if err != nil {
                return err
            }

            var config ResourceGroupExampleResourceModel
            if err := metadata.Decode(&config); err != nil {
                return fmt.Errorf("decoding: %+v", err)
            }

            param := resourcegroups.ResourceGroup{
                Location: location.Normalize(config.Location),
                Tags:     pointer.To(config.Tags),
            }
            if _, err := client.CreateOrUpdate(ctx, *id, param); err != nil {
                return fmt.Errorf("updating %s: %+v", id, err)
            }
            return nil
        },
    }
}

func (ResourceGroupExampleResource) Read() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        Timeout: 5 * time.Minute,
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient

            id, err := commonids.ParseResourceGroupID(metadata.ResourceData.Id())
            if err != nil {
                return err
            }

            resp, err := client.Get(ctx, *id)
            if err != nil {
                if response.WasNotFound(resp.HttpResponse) {
                    return metadata.MarkAsGone(id)
                }

                return fmt.Errorf("retrieving %s: %+v", id, err)
            }

            state := ResourceGroupExampleResourceModel{
                Name: id.ResourceGroupName,
            }

            if model := resp.Model; model != nil {
                state.Location = location.Normalize(model.Location)
                state.Tags = pointer.From(model.Tags)
                if props := model.Properties; props != nil {
                    // if there are properties to set into state do that here
                }
            }
            return metadata.Encode(&state)
        },
    }
}

func (ResourceGroupExampleResource) Delete() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        Timeout: 30 * time.Minute,
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := resourceclient.From(metadata.Client).ResourceGroupsClient

            id, err := commonids.ParseResourceGroupID(metadata.ResourceData.Id())
            if err != nil {
                return err
            }

            if err := client.DeleteThenPoll(ctx, *id, resourcegroups.DefaultDeleteOperationOptions()); err != nil {
                return fmt.Errorf("deleting %s: %+v", *id, err)
            }

            return nil
        },
    }
}

func (ResourceGroupExampleResource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
    return commonids.ValidateResourceGroupID
}
```

Things worth noting here:

- An argument must either be marked `ForceNew: true`, or added to `Update()` function.

- In addition to the `sdk.Resource` interface, we also have other interfaces, such as the `sdk.ResourceWithUpdate` interface, which includes an `update` method. Since these interfaces inherit from `sdk.Resource`, you do not need to redefine the `sdk.Resource` interface when defining them.

For example, in this case:

```
var _ sdk.ResourceWithUpdate = ResourceGroupExampleResource{}
```

- Historically, we used `pluginsdk.StateChangeConf` to address certain issues related to LRO APIs. This method has now been deprecated and replaced by custom pollers. Please refer to this [example](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/internal/services/maps/custompollers/maps_account_poller.go).

- Argument names must be wrapped in backticks in error messages.

For example, in this case:

```
"name": {
	Type:     pluginsdk.TypeString,
	Required: true,
	ForceNew: true,
	ValidateFunc: validation.StringMatch(
		regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-_]{0,78}[a-zA-Z0-9])?$"),
		"The `name` can only contain alphanumeric characters, underscores and dashes up to 80 characters in length.",
	),
},
```

- Wrap `model` and `properties` in backticks in error messages.

For example, in this case:

```
func (r ResourceGroupExampleResource) Update() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        ...
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            ...

            if existing.Model == nil {
               return fmt.Errorf("retrieving %s: `model` was nil", id)
            }

            if existing.Model.Properties == nil {
               return fmt.Errorf("retrieving %s: `properties` was nil", id)
            }

            ...
            return nil
        },
    }
}
```

- Avoid returning errors in `Update` or `CustomizeDiff` for valid configurations that cannot be updated in-place. Instead, use `ForceNew` in `CustomizeDiff` to trigger resource recreation.

```go
func (r ExampleResource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			...
			o, n := metadata.ResourceDiff.GetChange("zone_balancing_enabled")
			if o.(bool) != n.(bool) {
				// Changing `zone_balancing_enabled` from `false` to `true` requires the capacity of the sku to be greater than `1`.
				if !o.(bool) && n.(bool) && metadata.ResourceDiff.Get("worker_count").(int) < 2 {
					if err := metadata.ResourceDiff.ForceNew("zone_balancing_enabled"); err != nil {
						return err
					}
				}
			}

			...

			return nil
		},
	}
}
```

- When the return type of a `flatten...` function is a slice, it should return an empty slice instead of `nil` when the input is `nil` or empty. The `nil` check for the `input` parameter should be handled within the `flatten...` function. Avoid performing this check prior to calling the function.

:white_check_mark: **DO**

```go
func flattenModules(input *[]databases.Module) []ModuleModel {
	results := make([]ModuleModel, 0)
	if input == nil {
		return results
	}

	...
}
```

- When the return type of a `flatten...` function is a slice, it should return an empty slice instead of `nil` when the input is `nil` or empty. The `nil` check for the `input` parameter should be handled within the `flatten...` function. Avoid performing this check prior to calling the function.

:white_check_mark: **DO**

```go
func flattenModules(input *[]databases.Module) []ModuleModel {
	results := make([]ModuleModel, 0)
	if input == nil {
		return results
	}

	...
}
```

### Step 5: Adding Resource Identity (Required)

Every new resource adds Resource Identity, and the List Resource in step 6 depends on it. See the [Resource Identity](guide-resource-identity.md) guide.

### Step 6: Adding a List Resource (Required)

Every new resource includes a List Resource, which backs Terraform's `list` block (Terraform 1.14 and later). See the [List Resource](guide-list-resource.md) guide.

### Step 7: Register the new Resource

Resources are registered within the `registration.go` within each Service Package - and should look something like this:

```go
package resource

import "github.com/hashicorp/terraform-provider-azurerm/internal/sdk"

var _ sdk.TypedServiceRegistration = Registration{}

type Registration struct{}

// ...

// Resources returns a list of Resources supported by this Service
func (r Registration) Resources() []sdk.Resource {
    return []sdk.Resource{}
}
```

---

> **Note:** It's possible that the Service Registration (above) doesn't currently support Typed Resources, in which case you may need to add the following:

```go
var _ sdk.TypedServiceRegistration = Registration{}

type Registration struct {
}

func (Registration) Name() string {
    return "Some Service"
}

func (Registration) DataSources() []sdk.DataSource {
    return []sdk.DataSource{}
}

func (Registration) Resources() []sdk.Resource {
    return []sdk.Resource{}
}

func (Registration) WebsiteCategories() []string {
    return []string{
        "Some Service",
    }
}
```

> In this case you'll also need to add a line to register this Service Registration [in the list of Typed Service Registrations](https://github.com/hashicorp/terraform-provider-azurerm/blob/bd7c755b789fa131778ef93824cf3bae5caccf56/internal/provider/services.go#L109).

---

To register the Resource we need to add an instance of the struct used for the Resource to the list of Resources, for example:

```go
// Resources returns a list of Resources supported by this Service
func (Registration) Resources() []sdk.Resource {
    return []sdk.Resource{
        ResourceGroupExampleResource{},
    }
}
```

-> **Note:** When adding a new resource to the list, please ensure that the resources are sorted alphabetically.

At this point the Resource is registered, as when the Azure Provider builds up a list of supported Resources during initialization, it parses each of the Service Registrations to put together a definitive list of the Resources that we support.

This means that if you [Build the Provider](building-the-provider.md), at this point you should be able to apply the following Resource:

```hcl
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group_example" "test" {
  name     = "example-resources"
  location = "West Europe"
}

output "id" {
  value = azurerm_resource_group_example.test.id
}
```

### Step 8: Add Acceptance Test(s) for this Resource

We're going to test the Resource that we've just built by dynamically provisioning a Resource Group using the new `azurerm_resource_group_example` Resource.

Tests live alongside the resource implementation in `resource_test.go` inside `./internal/services/resource/resources/resource_group_example/`, using a `_test` package suffix:

```go
package resource_group_example_test

import (
    "context"
    "fmt"
    "testing"

    "github.com/hashicorp/go-azure-helpers/lang/pointer"
    "github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
    "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
    "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/check"
    "github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
    resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
    "github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ResourceGroupExampleResource struct{}

func TestAccResourceGroupExample_basic(t *testing.T) {
    data := acceptance.BuildTestData(t, "azurerm_resource_group_example", "test")
    r := ResourceGroupExampleResource{}

    data.ResourceTest(t, r, []acceptance.TestStep{
        {
            Config: r.basic(data),
            Check: acceptance.ComposeTestCheckFunc(
                check.That(data.ResourceName).ExistsInAzure(r),
            ),
        },
        data.ImportStep(),
    })
}

func TestAccResourceGroupExample_requiresImport(t *testing.T) {
    data := acceptance.BuildTestData(t, "azurerm_resource_group_example", "test")
    r := ResourceGroupExampleResource{}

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

func TestAccResourceGroupExample_complete(t *testing.T) {
    data := acceptance.BuildTestData(t, "azurerm_resource_group_example", "test")
    r := ResourceGroupExampleResource{}

    data.ResourceTest(t, r, []acceptance.TestStep{
        {
            Config: r.complete(data),
            Check: acceptance.ComposeTestCheckFunc(
                check.That(data.ResourceName).ExistsInAzure(r),
            ),
        },
        data.ImportStep(),
    })
}

func TestAccResourceGroupExample_update(t *testing.T) {
    data := acceptance.BuildTestData(t, "azurerm_resource_group_example", "test")
    r := ResourceGroupExampleResource{}

    data.ResourceTest(t, r, []acceptance.TestStep{
        {
            Config: r.basic(data),
            Check: acceptance.ComposeTestCheckFunc(
                check.That(data.ResourceName).ExistsInAzure(r),
            ),
        },
        data.ImportStep(),
        {
            Config: r.complete(data),
            Check: acceptance.ComposeTestCheckFunc(
                check.That(data.ResourceName).ExistsInAzure(r),
            ),
        },
        data.ImportStep(),
    })
}

func (ResourceGroupExampleResource) Exists(ctx context.Context, client sdk.ClientProvider, state *pluginsdk.InstanceState) (*bool, error) {
    id, err := commonids.ParseResourceGroupID(state.ID)
    if err != nil {
        return nil, err
    }

    resp, err := resourceclient.From(client).ResourceGroupsClient.Get(ctx, *id)
    if err != nil {
        return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
    }

    return pointer.To(resp.Model != nil), nil
}

func (ResourceGroupExampleResource) basic(data acceptance.TestData) string {
    return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group_example" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}
`, data.RandomInteger, data.Locations.Primary)
}

func (r ResourceGroupExampleResource) requiresImport(data acceptance.TestData) string {
    return fmt.Sprintf(`
%s

resource "azurerm_resource_group_example" "import" {
  name     = azurerm_resource_group_example.test.name
  location = azurerm_resource_group_example.test.location
}
`, r.basic(data))
}

func (ResourceGroupExampleResource) complete(data acceptance.TestData) string {
    return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group_example" "test" {
  name     = "acctestRG-%d"
  location = "%s"

  tags = {
    Hello = "World"
  }
}
`, data.RandomInteger, data.Locations.Primary)
}
```

Things worth noting here:

- The `name` argument within each resource definition should be prefixed with `acctest-` (unless this is disallowed by the API naming restrictions), avoid overly complex naming, and ensure any naming restrictions are followed. e.g. `name = "acctest-server"`.

There's a more detailed breakdown of how this works [in the Acceptance Testing reference](reference-acceptance-testing.md) - but to summarize what's going on here:

1. Test Terraform Configurations are defined as methods on the struct `ResourceGroupExampleResource` so that they're easily accessible (this helps to avoid them being unintentionally used in other resources).
2. The `acceptance.TestData` object contains a number of helpers, including both random integers, strings and the Azure Locations where resources should be provisioned - which are used to ensure when tests are run in parallel that we provision unique resources for testing purposes.
3. When one config helper is only used once inside `fmt.Sprintf`, pass it directly as the argument (for example `r.basic(data)`) instead of assigning a temporary variable first.
4. The `ApplyStep`'s apply the Terraform Configuration specified and then assert there's no changes after (e.g. `terraform apply` and then checking that `terraform plan` shows no changes).
5. The `ImportStep` takes the Resource ID for the Resource and runs `terraform import azurerm_resource_group_example.test {resourceId}`, checking that the fields defined in the state match the fields returned from the Read function.
6. We append `_test` to the Go package name (e.g. `resource_group_example_test`) since we need to be able to access both the `resource_group_example` package and the `acceptance` package (which would be a circular reference otherwise).

At this point we should be able to run this test.

### Step 9: Run the Acceptance Test(s)

Detailed [instructions on Running the Tests can be found in this guide](running-the-tests.md) - when a Service Principal is configured you can run the tests for just this resource package using:

```sh
make testacc TEST=./internal/services/resource/resources/resource_group_example TESTARGS='-run=TestAccResourceGroupExample_' TESTTIMEOUT='60m'
```

*(Or run across the whole service with `make acctests SERVICE='resource' TESTARGS='-run=TestAccResourceGroupExample_' TESTTIMEOUT='60m'`.)*

> **Note:** We're using the test prefix `TestAccResourceGroupExample_` and not the name of an individual test, but you can do that too by specifying `"(TestName1|TestName2)"` etc

Which should output:

```sh
==> Checking that code complies with gofmt requirements...
==> Checking that Custom Timeouts are used...
==> Checking that acceptance test packages are used...
TF_ACC=1 go test ./internal/services/resource/resources/resource_group_example -v -run=TestAccResourceGroupExample_ -timeout 60m -ldflags="-X=github.com/hashicorp/terraform-provider-azurerm/version.ProviderVersion=acc"
=== RUN   TestAccResourceGroupExample_basic
=== PAUSE TestAccResourceGroupExample_basic
=== CONT  TestAccResourceGroupExample_basic
--- PASS: TestAccResourceGroupExample_basic (88.15s)
=== RUN   TestAccResourceGroupExample_complete
=== PAUSE TestAccResourceGroupExample_complete
=== CONT  TestAccResourceGroupExample_complete
--- PASS: TestAccResourceGroupExample_complete (120.23s)
=== RUN   TestAccResourceGroupExample_requiresImport
=== PAUSE TestAccResourceGroupExample_requiresImport
=== CONT  TestAccResourceGroupExample_requiresImport
--- PASS: TestAccResourceGroupExample_requiresImport (116.15s)
PASS
ok  	github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/resources/resource_group_example	324.753s
```

### Step 10: Add Documentation for this Resource

At this point in time documentation for each Resource (and Data Source) is written manually, located within the `./website` folder - in this case this will be located at `./website/docs/r/resource_group_example.html.markdown`.

There is a tool within the repository to help scaffold the documentation for a Resource - the documentation for this Resource can be scaffolded via the following command:

```sh
$ make scaffold-website BRAND_NAME="Resource Group Example" RESOURCE_NAME="azurerm_resource_group_example" RESOURCE_TYPE="resource" RESOURCE_ID="/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/group1"
```

The documentation should look something like below - containing both an example usage and the required, optional and computed fields:

````markdown
---
subcategory: "Base"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_resource_group_example"
description: |-
  Manages a Resource Group.
---

# azurerm_resource_group_example

Manages a Resource Group.

## Example Usage

```hcl
resource "azurerm_resource_group_example" "example" {
  name     = "example-resource-group"
  location = "West Europe"
}
```

## Arguments Reference

The following arguments are supported:

* `location` - (Required) The Azure Region where the Resource Group should exist. Changing this forces a new resource to be created.

* `name` - (Required) The Name which should be used for this Resource Group. Changing this forces a new resource to be created.

---

* `tags` - (Optional) A mapping of tags which should be assigned to the Resource Group.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Resource Group.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Resource Group.
* `read` - (Defaults to 5 minutes) Used when retrieving the Resource Group.
* `update` - (Defaults to 30 minutes) Used when updating the Resource Group.
* `delete` - (Defaults to 30 minutes) Used when deleting the Resource Group.

## Import

Resource Groups can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_resource_group_example.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example
```
````

### Step 11: Send the Pull Request

See [our recommendations for opening a Pull Request](guide-opening-a-pr.md).
