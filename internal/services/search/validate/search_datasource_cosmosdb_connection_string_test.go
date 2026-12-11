// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import "testing"

// Validates bespoke Cosmos DB connection string format rules (NoSQL account key and managed identity formats).
func TestSearchDatasourceCosmosDBConnectionString(t *testing.T) {
	cases := []struct {
		Input string
		Valid bool
	}{
		{
			Input: "",
			Valid: false,
		},
		{
			Input: "invalid-connection-string",
			Valid: false,
		},
		{
			Input: "some=random;key=value;pairs=here",
			Valid: false,
		},
		{
			Input: "ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.DocumentDB/databaseAccounts/cosmos;Database=mydb;",
			Valid: true,
		},
		{
			Input: "ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.DocumentDB/databaseAccounts/cosmos;Database=mydb;IdentityAuthType=AccessToken;",
			Valid: true,
		},
		{
			Input: "ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.DocumentDB/databaseAccounts/cosmos;",
			Valid: false,
		},
		{
			Input: "AccountEndpoint=https://mycosmos.documents.azure.com;AccountKey=abc123==;Database=mydb",
			Valid: true,
		},
		{
			Input: "AccountEndpoint=https://mycosmos.documents.azure.com;AccountKey=abc123==;",
			Valid: false,
		},
		{
			Input: "AccountEndpoint=https://mycosmos.documents.azure.com;Database=mydb;",
			Valid: false,
		},
		{
			Input: "ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.DocumentDB/databaseAccounts/cosmos;Database=mydb;AccountEndpoint=https://mycosmos.documents.azure.com",
			Valid: false,
		},
		{
			Input: "ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.DocumentDB/databaseAccounts/cosmos;Database=mydb;AccountKey=abc123==",
			Valid: false,
		},
	}

	for _, tc := range cases {
		_, errors := SearchDatasourceCosmosDBConnectionString(tc.Input, "connection_string_wo")
		valid := len(errors) == 0

		if tc.Valid != valid {
			t.Fatalf("expected %t but got %t for input %q", tc.Valid, valid, tc.Input)
		}
	}
}
