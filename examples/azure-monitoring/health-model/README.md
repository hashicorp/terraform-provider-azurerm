## Example: Azure Monitor Health Model

This example creates two Storage Accounts, an Action Group, and an Azure Monitor Health Model. It gives the System Assigned Managed Identity of the model the `Reader` role on the Resource Group. An Authentication Setting selects that identity for queries against data sources.

This example manages the root Entity through `root_entity_name`. It sets a display name, a health objective, dependency aggregation, and an unhealthy alert on the root Entity. It also creates a child Storage Account Entity from a Signal Definition and connects it to the root Entity.

It adds a Discovery Rule to find the second Storage Account.

Before you apply this example, register `Microsoft.CloudHealth` in the target subscription and list the supported regions.

```sh
az provider register --namespace Microsoft.CloudHealth --wait
az provider show --namespace Microsoft.CloudHealth --query "resourceTypes[?resourceType=='healthmodels'].locations[]"
```

Set `location` to one of the regions from that list.