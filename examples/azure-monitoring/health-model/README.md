## Example: Azure Monitor Health Model

This example creates two Storage Accounts and an Azure Monitor Health Model. It grants the model's System Assigned Managed Identity `Reader` on the Resource Group. An Authentication Setting selects that identity for data source queries.

It also creates an entity with the Storage Account's Availability metric as it's Signal by using a Signal Definition.

It's also adding a Discovery Rule to find the second Storage Account.

Register `Microsoft.CloudHealth` in the target subscription and list the supported regions before applying.

```sh
az provider register --namespace Microsoft.CloudHealth --wait
az provider show --namespace Microsoft.CloudHealth --query "resourceTypes[?resourceType=='healthmodels'].locations[]"
```

Set `location` to one of the returned regions.