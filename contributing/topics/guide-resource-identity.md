# Guide: Resource Identity

This guide covers adding Resource Identity to a new or existing resource. For more information on Resource Identity, see [Resources - Identity](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/identity).

Every new resource needs Resource Identity, and [List Resources](guide-list-resource.md) depend on it. If yours cannot support it, see the caveats below and say so in the PR.

## Adding Resource Identity

### Typed Resources

To add Resource Identity to a typed resource, we will need to implement the `sdk.ResourceWithIdentity` interface and modify the `Read()` function.

1. Define a variable of type `sdk.ResourceWithIdentity` and assign it a value of the resource type struct.

    ```go
    package example

    import "github.com/hashicorp/terraform-provider-azurerm/internal/sdk"

    type ExampleResource struct{}

    var _ sdk.ResourceWithIdentity = ExampleResource{}
    ```

2. Add the `Identity()` method, this method should return a pointer to the correct resource ID, if you are unsure, you can reference the `IDValidationFunc` method, the ID that is being validated here is the one you'll want to use.

    ```go
    package example

    import "github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
    import "github.com/hashicorp/go-azure-helpers/resourceids"

    type ExampleResource struct{}

    var _ sdk.ResourceWithIdentity = ExampleResource{}

    func (r ExampleResource) Identity() resourceids.ResourceId {
        return &examplepackage.ExampleResourceId{}
    }
    ```

3. Update the `Create()` function to include a step setting the Resource Identity data into state, this should be done right after we set the `id` attribute. Resource Identity data does not have to be set manually, we can make use of the `pluginsdk.SetResourceIdentityData` helper function.

    ```go
    func (r ExampleResource) Create() sdk.ResourceFunc {
        return sdk.ResourceFunc{
            Timeout: 30 * time.Minute,
            Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
                client := exampleclient.From(metadata.Client).ExampleClient

                id := examplepackage.NewExampleResourceID(account.From(metadata.Client).SubscriptionId, model.ResourceGroupName, model.Name)

                ...

                // If the resource uses a `CallbackThenPoll` method, ensure the callback function is updated to `SetIDAndIdentityCallBack`.
                if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, param, metadata.SetIDAndIdentityCallback(&id)); err != nil {
                    return fmt.Errorf("creating %s: %+v", &id, err)
                }

                metadata.SetID(id)
                return pluginsdk.SetResourceIdentityData(metadata.ResourceData, id)
            },
        }
    }
    ```

   > **Note:** While this may seem redundant given `Read()` gets called after `Create()`, this is done to prevent `Missing Resource Identity After Create` errors, in the event something errors after setting the `id` attribute.

4. Update the `Read()` function to include a step setting the Resource Identity data into state.

    ```go
    func (r ExampleResource) Read() sdk.ResourceFunc {
        return sdk.ResourceFunc{
            Timeout: 5 * time.Minute,
            Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
                client := exampleclient.From(metadata.Client).ExampleClient
                id, err := examplepackage.ParseExampleResourceID(metadata.ResourceData.Id())
                if err != nil {
                    return err
                }

                ...

                if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
                    return err
                }

                return metadata.Encode(&model)
            },
        }
    }
    ```

5. Add an acceptance test to ensure the identity data is accurately set into state, please reference [Resource Identity Tests](#resource-identity-tests).

#### Composite Resource IDs (Typed Resources)

If the resource uses a `commonids.CompositeResourceID`, implement `sdk.ResourceWithCompositeIdentity` (mutually exclusive with `sdk.ResourceWithIdentity`) and return the composite ID along with the two distinct identity attribute names:

```go
var _ sdk.ResourceWithCompositeIdentity = ExampleAssociationResource{}

func (r ExampleAssociationResource) CompositeIdentity() (resourceids.ResourceId, string, string) {
    return commonids.NewCompositeResourceID(&examplepackage.FirstId{}, &examplepackage.SecondId{}), "first_id", "second_id"
}
```

In `Create()` and `Read()`, set identity data using `metadata.SetIDAndCompositeIdentityCallback` (for `CallbackThenPoll`) and `pluginsdk.SetCompositeResourceIdentityData`:

```go
if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, param, metadata.SetIDAndCompositeIdentityCallback(id, "first_id", "second_id")); err != nil {
    return fmt.Errorf("creating %s: %+v", id, err)
}

metadata.SetID(id)
if err := pluginsdk.SetCompositeResourceIdentityData(metadata.ResourceData, id, "first_id", "second_id"); err != nil {
    return err
}
```

### Untyped Resources

To add Resource Identity to an untyped resource, follow the steps below.

1. Add the `Identity` schema. Here, we make use of the `pluginsdk.GenerateIdentitySchema` function, which takes in a pointer to a `resourceids.ResourceId`. The ID provided here should be the same as the ID that is being parsed in the `Importer` field.

    ```go
    package example

    import (
        "github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
    )

    func resourceExample() *pluginsdk.Resource {
        return &pluginsdk.Resource{
            Create: resourceExampleCreate,
            Read: resourceExampleRead,
            Update: resourceExampleUpdate,
            Delete: resourceExampleDelete,

            Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
                _, err := examplepackage.ParseExampleID(id)
                return err
            }),

            // We will be including the new `Identity` field
            Identity: &pluginsdk.ResourceIdentity{
                SchemaFunc: pluginsdk.GenerateIdentitySchema(&examplepackage.ExampleId{}),
            },

            ...
        }
    }
    ```

2. Update the `Importer` field, we'll want to use the `pluginsdk.ImporterValidatingIdentity` function and provide it with the same resource ID as the `pluginsdk.GenerateIdentitySchema` function.

    ```go
        package example

        import (
            "github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
        )

        func resourceExample() *pluginsdk.Resource {
            return &pluginsdk.Resource{
                Create: resourceExampleCreate,
                Read: resourceExampleRead,
                Update: resourceExampleUpdate,
                Delete: resourceExampleDelete,

                Importer: pluginsdk.ImporterValidatingIdentity(&examplepackage.ExampleId{}),

                // We will be including the new `Identity` field
                Identity: &pluginsdk.ResourceIdentity{
                    SchemaFunc: pluginsdk.GenerateIdentitySchema(&examplepackage.ExampleId{}),
                },

                ...
            }
        }
    ```

3. Update the `resourceExampleCreate()` function to include a step setting the Resource Identity data into state, this should be done right after we set the `id` attribute. Resource Identity data does not have to be set manually, we can make use of the `pluginsdk.SetResourceIdentityData` helper function.

    ```go
    func resourceExampleCreate(d *pluginsdk.ResourceData, meta any) error {
        client := exampleclient.From(meta).ExampleClient
        ctx, cancel := timeouts.ForCreate(meta, d)
        defer cancel()

        id := examplepackage.NewExampleResourceID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

        ...

        // If the resource uses a `CallbackThenPoll` method, ensure the callback function is updated to `SetIDAndIdentityCallback`.
        if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, param, sdk.SetIDAndIdentityCallback(meta, &id, d)); err != nil {
            return fmt.Errorf("creating %s: %+v", id, err)
        }

        d.SetId(id.ID())
        if err := pluginsdk.SetResourceIdentityData(d, &id); err != nil {
            return err
        }

        return resourceExampleRead(d, meta)
    }
    ```

   > **Note:** While this may seem redundant given `resourceExampleRead()` gets called after `resourceExampleCreate()`, this is done to prevent `Missing Resource Identity After Create` errors, in the event a function call errors after setting the `id` attribute.

4. Update the `resourceExampleRead` function to include a step setting the Resource Identity data into state. Resource Identity data does not have to be set manually, we can make use of the `pluginsdk.SetResourceIdentityData` helper function.

    ```go
        func resourceExampleRead(d *pluginsdk.ResourceData, meta any) error {
            client := exampleclient.From(meta).ExampleClient
            ctx, cancel := timeouts.ForRead(meta, d)
            defer cancel()

            id, err := examplepackage.ParseExampleResourceID(d.Id())
            if err != nil {
                return err
            }

            ...

            // Usually we can simply replace the final `return nil` line with the return below.
            return pluginsdk.SetResourceIdentityData(d, id)
        }
    ```

5. Add an acceptance test to ensure the identity data is accurately set into state, please reference [Resource Identity Tests](#resource-identity-tests).

#### Composite Resource IDs (Untyped Resources)

If the resource uses a `commonids.CompositeResourceID`, use `pluginsdk.GenerateCompositeIdentitySchema` and `pluginsdk.ImporterValidatingCompositeIdentity` with the two explicit identity attribute names, and populate state with `sdk.SetIDAndCompositeIdentityCallback` / `pluginsdk.SetCompositeResourceIdentityData`:

```go
func resourceExampleAssociation() *pluginsdk.Resource {
    compositeId := commonids.NewCompositeResourceID(&examplepackage.FirstId{}, &examplepackage.SecondId{})

    return &pluginsdk.Resource{
        // ...
        Importer: pluginsdk.ImporterValidatingCompositeIdentity(compositeId, "first_id", "second_id"),

        Identity: &schema.ResourceIdentity{
            SchemaFunc: pluginsdk.GenerateCompositeIdentitySchema(compositeId, "first_id", "second_id"),
        },
    }
}
```

In `Create()` and `Read()`:

```go
if err := pluginsdk.SetCompositeResourceIdentityData(d, id, "first_id", "second_id"); err != nil {
    return err
}
```

## Resource Identity Tests

Just like the schema, Resource Identity tests are entirely generated. This is done by adding a `go:generate` comment. Both untyped and typed resources use the same format. To make this easy to find and modify, place it underneath the imports.

The schema is generated for us by taking different parts of the ID and converting them to snake_case. By default, if the last segment ends in `Name`, it will not be converted to snake case in the schema but rather set to `name`.

For most resources no flags are needed. The tool reads the ID struct from the file, from `Identity()` on a typed resource or the `GenerateIdentitySchema` call on an untyped one, and maps each field to its snake_case name, with the last segment becoming `name`:

```go
//go:generate go run ../../../../tools/generator-tests resourceidentity
```

If your resource uses a **Virtual Identity** (a sub-resource that inherits its ID entirely from a parent resource), you will need to specify the `-parent-id` flag with the name of the parent ID property in the schema (e.g. `-parent-id workspace_id`). The tool will automatically expand this to map all ID fields to that parent ID.

```go
//go:generate go run ../../../../tools/generator-tests resourceidentity -parent-id parent_resource_id
```

> **Note:** If a resource ID doesn't include the `subscription_id` segment, omit it from the tests by using `-no-subscription-id`.

If your resource tests are collocated in a parent resource package to run in a sequential test suite (e.g. `network_watcher`), specify `-test-sequential` and `-parent-resource`:

```go
//go:generate go run ../../../../tools/generator-tests resourceidentity -test-sequential -parent-resource network_watcher
```

The generator automatically places the generated test file into the parent subpackage directory with the parent test package name (e.g. `package network_watcher_test`).

### How the Generator Works (AST Inference)

The generator reduces boilerplate by using Abstract Syntax Tree (AST) inference to automatically map the properties of an ID struct to the resource schema.

- **Typed SDK Wrappers:** It scans the `.go` file for the `Identity()` method to locate the identity struct, and the `IdentityType()` method to determine if it is a Virtual Identity.
- **Legacy (Untyped) Resources:** It scans for the `pluginsdk.GenerateIdentitySchema(&struct{}, ...)` function call in the schema definition, extracting the identity struct from the first argument and checking if the second argument is `pluginsdk.ResourceTypeForIdentityVirtual`.
- By parsing the returned `commonids` or `resourceids` struct from either pattern, it inherently knows the fields required (e.g., `SubscriptionId`, `ResourceGroupName`, `StorageAccountName`).
- It converts these properties to `snake_case` (e.g., `resource_group_name`).
- By convention, the final identifier segment (e.g., `StorageAccountName`) is converted to `name` unless the resource is identified as a **Virtual Identity**.

### Self-Correcting Generator Tags

The `generator-tests` tool has "self-correcting" capabilities. When you run `make generate`, the tool will automatically clean up your `//go:generate` tag if it contains redundant flags:

**What the self-correcting logic CAN do:**

- **Flag Stripping:** If you provide explicit `-compare-values`, `-known-values`, or `-resource-name` flags that perfectly match what the AST infers, the generator will automatically strip those flags from your `.go` file to keep the tag clean and concise (Zero-Flags).
- **Auto-Formatting:** When the generator rewrites the tag, it automatically runs `gofumpt` on the file so that no whitespace formatting issues are introduced.
- **Virtual Identity Resolution:** If a resource is detected as Virtual (via `IdentityType()`) and you supply `-parent-id "xyz"`, the generator automatically expands the mapping for all the struct's fields (including `subscription_id`) to that `-parent-id`.

**What the self-correcting logic CANNOT do:**

- **Guess a Virtual Identity's Parent ID without an anchor:** While the AST detects that a resource is Virtual, it cannot magically guess which property in the schema acts as the parent ID. Therefore, you **must** supply the `-parent-id "xyz"` flag explicitly for Virtual Identities. (If the resource uses the legacy explicit `-compare-values` for *every* field pointing to the exact same parent ID, the generator *can* infer and upgrade it to `-parent-id`, but for new resources, `-parent-id` is required).
- **Remove non-standard configurations:** If you explicitly provide `-properties` or `-compare-values` mappings that deviate intentionally from the standard struct field names, the generator will leave those flags intact.
- **Resolve arbitrary types:** The AST inference relies on locating the standard identity structs in the `commonids` or `resourceids` packages, or inside the provider namespace. If the identity struct is deeply aliased or nested in a way it cannot trace, it will fall back and require explicit flags.

There are edge cases where the AST inference cannot automatically map the properties. In these rare cases, you can fallback to explicitly defining them using `-properties` and `-compare-values`. All fields in the ID struct must be mapped to one of these options if explicit mapping is used.

- `-properties`: This flag specifies the 1:1 relationship between the Resource Schema and the Resource Identity Schema fields (i.e name, resource_group_name, etc), this would be specified as `name,resource_group_name`. If the schema property name does not match the Resource Identity schema name these should be mapped accordingly. This would be specified as `{id_field_name}:{schema_field_name}`, e.g. `api_management_id:api_management_name`.

- `-compare-values`: This flag allows for comparing values that are exposed in the resource schema through another resource ID. This comes up when we use a parent resource ID in the schema but the Resource Identity Schema uses the individual parts of that parent ID. This would be specified as `{id_field_name}:{schema_field_id_name}`, e.g. `subscription_id:virtual_network_id,virtual_network_name:virtual_network_id`.

Please reference the [Resource Identity Test Generator](../../internal/tools/generator-tests/generators/resource_identity.go) for additional options that are used less frequently.

```go
package example

import (
    "time"

    "github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	exampleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/example/client"
)

// A basic example where the tool infers everything
//go:generate go run ../../../../tools/generator-tests resourceidentity

// An example where the resource is a sub-resource utilizing a Virtual Identity
//go:generate go run ../../../../tools/generator-tests resourceidentity -parent-id parent_resource_id

// An example of a resource ID that doesn't contain the `subscription_id` segment, e.g. management groups
//go:generate go run ../../../../tools/generator-tests resourceidentity -no-subscription-id

// An example of a resource running in a parent sequential suite
//go:generate go run ../../../../tools/generator-tests resourceidentity -test-sequential -parent-resource parent_resource

type ExampleResource struct{}

var _ sdk.ResourceWithIdentity = ExampleResource{}

func (r ExampleResource) Identity() resourceids.ResourceId {
    return &examplepackage.ExampleResourceId{}
}

func (r ExampleResource) Read() sdk.ResourceFunc {
    return sdk.ResourceFunc{
        Timeout: 5 * time.Minute,
        Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
            client := exampleclient.From(metadata.Client).ExampleClient
            id, err := examplepackage.ParseExampleResourceID(metadata.ResourceData.Id())
            if err != nil {
                return err
            }

            ...

            if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
                return err
            }

            return metadata.Encode(&model)
        },
    }
}
```
