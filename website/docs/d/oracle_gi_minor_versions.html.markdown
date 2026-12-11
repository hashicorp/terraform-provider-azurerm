---
subcategory: "Oracle"
layout: "azurerm"
page_title: "Azure Resource Manager: Data Source: azurerm_oracle_gi_minor_versions"
description: |-
  Gets the list of Oracle Grid Infrastructure minor versions.
---

# Data Source: azurerm_oracle_gi_minor_versions

Use this data source to find the Oracle Grid Infrastructure minor versions and their image OCIDs for a given Grid Infrastructure version.

## Example Usage

```hcl
data "azurerm_oracle_gi_minor_versions" "example" {
  location                    = "uksouth"
  grid_infrastructure_version = "26.0.0.0"
  shape_family                = "EXADB_XS"
  zone                        = "1"
}

output "grid_image_ocids" {
  value = data.azurerm_oracle_gi_minor_versions.example.versions[*].grid_image_ocid
}
```

## Arguments Reference

The following arguments are supported:

* `location` - (Required) The Azure Region to query for Oracle Grid Infrastructure minor versions.

* `grid_infrastructure_version` - (Required) The Oracle Grid Infrastructure version to query, such as `26.0.0.0`.

* `shape_family` - (Required) The Oracle shape family to query. Possible values are `EXADATA` and `EXADB_XS`.

---

* `zone` - (Optional) The Azure availability zone to query.

-> **Note:** Specify `zone` when the region supports availability zones.

## Attributes Reference

In addition to the Arguments listed above - the following Attributes are exported:

* `id` - The ID of the Oracle Grid Infrastructure minor versions data source.

* `versions` - A `versions` block as defined below.

---

A `versions` block exports the following:

* `id` - The ID of the Oracle Grid Infrastructure minor version.

* `grid_image_ocid` - The Oracle Cloud Identifier (OCID) of the Grid Infrastructure image.

* `name` - The name of the Oracle Grid Infrastructure minor version.

* `version` - The Oracle Grid Infrastructure minor version.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `read` - (Defaults to 5 minutes) Used when retrieving the Oracle Grid Infrastructure minor versions.

## API Providers
<!-- This section is generated, changes will be overwritten -->
This data source uses the following Azure API Providers:

* `Oracle.Database` - 2025-09-01
