## Example: Azure Monitor Health Model

This example creates two Storage Accounts and an Azure Monitor Health Model. It grants the model's System Assigned Managed Identity `Reader` on the Resource Group. An Authentication Setting selects that identity for data source queries.

An Entity uses a Signal Definition to evaluate the first Storage Account's `Availability` metric alongside its Azure Resource Health state. A Relationship connects the Entity to the model's root. A Discovery Rule uses Azure Resource Graph to find the second Storage Account. Discovery can take a few minutes after apply.

Register `Microsoft.CloudHealth` in the target subscription and list the supported regions before applying.

```sh
az provider register --namespace Microsoft.CloudHealth --wait
az provider show --namespace Microsoft.CloudHealth --query "resourceTypes[?resourceType=='healthmodels'].locations[]"
```

Set `location` to one of the returned regions. Use a globally unique `prefix` that starts with a letter and contains up to 22 lowercase letters or digits.
