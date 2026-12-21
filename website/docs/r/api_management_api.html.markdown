---
subcategory: "API Management"
layout: "azurerm"
page_title: "Azure Resource Manager: azurerm_api_management_api"
description: |-
  Manages an API within an API Management Service.
---

# azurerm_api_management_api

Manages an API within an API Management Service.

## Example Usage

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_api_management" "example" {
  name                = "example-apim"
  location            = azurerm_resource_group.example.location
  resource_group_name = azurerm_resource_group.example.name
  publisher_name      = "My Company"
  publisher_email     = "company@terraform.io"

  sku_name = "Developer_1"
}

resource "azurerm_api_management_api" "example" {
  name                = "example-api"
  resource_group_name = azurerm_resource_group.example.name
  api_management_name = azurerm_api_management.example.name
  revision            = "1"
  display_name        = "Example API"
  path                = "example"
  protocols           = ["https"]
  import {
    content_format = "swagger-link-json"
    content_value  = "https://raw.githubusercontent.com/hashicorp/terraform-provider-azurerm/refs/heads/main/internal/services/apimanagement/testdata/api_management_api_schema_swagger.json"
  }
}
```

## Arguments Reference

The following arguments are supported:

* `name` - (Required) The name of the API Management API. Changing this forces a new resource to be created.

* `api_management_name` - (Required) The Name of the API Management Service where this API should be created. Changing this forces a new resource to be created.

* `resource_group_name` - (Required) The Name of the Resource Group where the API Management API exists. Changing this forces a new resource to be created.

* `revision` - (Required) The Revision which used for this API. Changing this forces a new resource to be created.

---

* `api_type` - (Optional) Type of API. Possible values are `graphql`, `http`, `soap`, and `websocket`. Defaults to `http`.

* `display_name` - (Optional) The display name of the API.

* `path` - (Optional) The Path for this API Management API, which is a relative URL which uniquely identifies this API and all of its resource paths within the API Management Service.

* `protocols` - (Optional) A list of protocols the operations in this API can be invoked. Possible values are `http`, `https`, `ws`, and `wss`.

-> **Note:** `display_name`, `path` and `protocols` are required when `source_api_id` is not set.

* `contact` - (Optional) A `contact` block as defined below.

* `description` - (Optional) A description of the API Management API, which may include HTML formatting tags.

* `import` - (Optional) A `import` block as defined below.

-> **Note:** The `display_name`, `description`, `contact`, and `license` fields can be imported by the `import` block, which might cause a drift if these fields are set along with the `import` block.

* `license` - (Optional) A `license` block as defined below.

* `oauth2_authorization` - (Optional) An `oauth2_authorization` block as defined below.

* `openid_authentication` - (Optional) An `openid_authentication` block as defined below.

* `service_url` - (Optional) Absolute URL of the backend service implementing this API.

-> **Note:** The `service_url` is required when `api_type` is specified as `websocket`.

* `subscription_key_parameter_names` - (Optional) A `subscription_key_parameter_names` block as defined below.

* `subscription_required` - (Optional) Should this API require a subscription key? Defaults to `true`.

* `terms_of_service_url` - (Optional) Absolute URL of the Terms of Service for the API.

* `version` - (Optional) The Version number of this API, if this API is versioned.

* `version_set_id` - (Optional) The ID of the Version Set which this API is associated with.

-> **Note:** When `version` is set, `version_set_id` must also be specified

* `revision_description` - (Optional) The description of the API Revision of the API Management API.

* `version_description` - (Optional) The description of the API Version of the API Management API.

* `source_api_id` - (Optional) The API id of the source API, which could be in format `azurerm_api_management_api.example.id` or in format `azurerm_api_management_api.example.id;rev=1`

---

A `contact` block supports the following:

* `email` - (Optional) The email address of the contact person/organization.

* `name` - (Optional) The name of the contact person/organization.

* `url` - (Optional) Absolute URL of the contact information.

---

A `import` block supports the following:

* `content_format` - (Required) The format of the content from which the API Definition should be imported. Possible values are: `openapi`, `openapi+json`, `openapi+json-link`, `openapi-link`, `swagger-json`, `swagger-link-json`, `wadl-link-json`, `wadl-xml`, `wsdl` and `wsdl-link`.

* `content_value` - (Required) The Content from which the API Definition should be imported. When a `content_format` of `*-link-*` is specified this must be a URL, otherwise this must be defined inline. The URL must be accessible and return a valid document; otherwise, deployment may fail.

* `translate_required_query_parameters` - (Optional) The strategy for translating required query parameters into operation templates. Possible values are `query` and `template`.

-> **Note:** `translate_required_query_parameters` only applies when `content_format` is `openapi`, `openapi+json`, `openapi+json-link`, or `openapi-link`. When set to `query`, required query parameters are imported as query parameters instead of being included in the operation URL template. When omitted, the API Management service includes required query parameters in the operation URL template.

* `wsdl_selector` - (Optional) A `wsdl_selector` block as defined below, which allows you to limit the import of a WSDL to only a subset of the document. This can only be specified when `content_format` is `wsdl` or `wsdl-link`.

---

A `license` block supports the following:

* `name` - (Optional) The name of the license .

* `url` - (Optional) Absolute URL of the license.

---

A `oauth2_authorization` block supports the following:

* `authorization_server_name` - (Required) OAuth authorization server identifier. The name of an [OAuth2 Authorization Server](https://www.terraform.io/docs/providers/azurerm/r/api_management_authorization_server.html).

* `scope` - (Optional) Operations scope.

---

A `openid_authentication` block supports the following:

* `openid_provider_name` - (Required) OpenID Connect provider identifier. The name of an [OpenID Connect Provider](https://www.terraform.io/docs/providers/azurerm/r/api_management_openid_connect_provider.html).

* `bearer_token_sending_methods` - (Optional) How to send token to the server. A list of zero or more methods. Valid values are `authorizationHeader` and `query`.

---

A `subscription_key_parameter_names` block supports the following:

* `header` - (Required) The name of the HTTP Header which should be used for the Subscription Key.

* `query` - (Required) The name of the QueryString parameter which should be used for the Subscription Key.

---

A `wsdl_selector` block supports the following:

* `service_name` - (Required) The name of service to import from WSDL.

* `endpoint_name` - (Required) The name of endpoint (port) to import from WSDL.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the API Management API.

* `is_current` - Is this the current API Revision?

* `is_online` - Is this API Revision online/accessible via the Gateway?

* `version` - The Version number of this API, if this API is versioned.

* `version_set_id` - The ID of the Version Set which this API is associated with.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 minutes) Used when creating the API Management API.
* `read` - (Defaults to 5 minutes) Used when retrieving the API Management API.
* `update` - (Defaults to 30 minutes) Used when updating the API Management API.
* `delete` - (Defaults to 30 minutes) Used when deleting the API Management API.

## Import

API Management API's can be imported using the `resource id`, e.g.

```shell
terraform import azurerm_api_management_api.example /subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/mygroup1/providers/Microsoft.ApiManagement/service/instance1/apis/api1;rev=1
```

## API Providers
<!-- This section is generated, changes will be overwritten -->
This resource uses the following Azure API Providers:

* `Microsoft.ApiManagement` - 2022-08-01
