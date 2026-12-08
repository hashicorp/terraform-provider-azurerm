---
subcategory: "App Service (Web Apps)"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_static_web_app"
description: |-
  Manages a Static Web App.
---

# azurerm_static_web_app

Manages an App Service Static Web App.

~> **Note:** Creating this resource uses the Azure Resource Manager API, which creates the Static Web App with `provider` set to `None`. That API does not support the GitHub App registration flow, so GitHub integration is absent (no deploy webhook is created and no GitHub App is installed on the repository) and managed Functions are not deployed. A GitHub Actions deployment of the app and its managed Functions, for example with `Azure/static-web-apps-deploy`, errors because no deploy token is issued. Create the Static Web App with `az staticwebapp create --source`, which performs the GitHub App registration and sets `provider` to `GitHub`, then import it. After import, `terraform apply` can be used for later configuration and app settings updates. Only the initial creation requires the Azure CLI. For example:

```shell
az staticwebapp create \
  --name example \
  --resource-group example-resources \
  --location "West Europe" \
  --source https://github.com/example/example \
  --branch main \
  --login-with-github

terraform import azurerm_static_web_app.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-resources/providers/Microsoft.Web/staticSites/example
```

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_static_web_app" "example" {
  name                = "example"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name which should be used for this Static Web App. Changing this forces a new Static Web App to be created.

* `location` - (Required) The Azure Region where the Static Web App should exist. Changing this forces a new Static Web App to be created.

* `resource_group_name` - (Required) The name of the Resource Group where the Static Web App should exist. Changing this forces a new Static Web App to be created.

* `basic_auth` - (Optional) A `basic_auth` block as defined below.

* `configuration_file_changes_enabled` - (Optional) Should changes to the configuration file be permitted. Defaults to `true`.

* `preview_environments_enabled` - (Optional) Are Preview (Staging) environments enabled. Defaults to `true`.

* `public_network_access_enabled` - (Optional) Should public network access be enabled for the Static Web App. Defaults to `true`.

* `sku_tier` - (Optional) Specifies the SKU tier of the Static Web App. Possible values are `Free` or `Standard`. Defaults to `Free`.

* `sku_size` - (Optional) Specifies the SKU size of the Static Web App. Possible values are `Free` or `Standard`. Defaults to `Free`.

* `identity` - (Optional) An `identity` block as defined below.

* `app_settings` - (Optional) A key-value pair of App Settings.

~> **Note:** If using the `api_key` to deploy a Static Web App from a CI/CD pipeline or other source, `repository_branch` and `repository_url` will get updated in Azure, but it is not possible to set `repository_token` in that case. Use a `lifecycle` block to `ignore_changes` for `repository_branch` and`repository_url` if that is your deployment scenario.

* `repository_branch` - (Optional) Repository branch to use for the Static Web App. `repository_url` and `repository_token` must also be set.

* `repository_url` - (Optional) Repository URL to use for the Static Web App. `repository_branch` and `repository_token` must also be set.

* `repository_token` - (Optional) Repository Token with `admin` privileges to use for the Static Web App. `repository_branch` and `repository_url` must also be set.

* `tags` - (Optional) A mapping of tags to assign to the resource.

---

An `identity` block supports the following:

* `type` - (Required) The Type of Managed Identity assigned to this Static Web App resource. Possible values are `SystemAssigned` and `UserAssigned`.

* `identity_ids` - (Optional) A list of Managed Identity IDs which should be assigned to this Static Web App resource.

---

A `basic_auth` block supports the following:

* `password` - (Required) The password for the basic authentication access. 

* `environments` - (Required) The Environment types to use the Basic Auth for access. Possible values include `AllEnvironments` and `StagingEnvironments`.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Static Web App.

* `api_key` - The API key of this Static Web App, which is used for later interacting with this Static Web App from other clients, e.g. GitHub Action.

* `default_host_name` - The default host name of the Static Web App.


## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the Static Web App.
* `read` - (Defaults to 5 minutes) Used when retrieving the Static Web App.
* `update` - (Defaults to 30 minutes) Used when updating the Static Web App.
* `delete` - (Defaults to 30 minutes) Used when deleting the Static Web App.

## Import

Static Web Apps can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_static_web_app.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/group1/providers/Microsoft.Web/staticSites/my-static-site1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.Web` - 2023-01-01
