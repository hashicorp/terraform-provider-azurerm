// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import "testing"

func TestSearchDatasourceDataLakeStorageGen2ConnectionString(t *testing.T) {
	cases := []struct {
		Input string
		Valid bool
	}{
		{
			Input: "",
			Valid: false,
		},
		{
			Input: "ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/sa;",
			Valid: true,
		},
		{
			Input: "DefaultEndpointsProtocol=https;AccountName=mystorageaccount;AccountKey=abc123==;",
			Valid: true,
		},
		{
			Input: "BlobEndpoint=https://mystorageaccount.blob.core.windows.net;SharedAccessSignature=sv=2021-06-08&sig=abc123;",
			Valid: true,
		},
		{
			Input: "ContainerSharedAccessUri=https://mystorageaccount.blob.core.windows.net/container?sv=2021-06-08&sig=abc123",
			Valid: false,
		},
	}

	for _, tc := range cases {
		_, errors := SearchDatasourceDataLakeStorageGen2ConnectionString(tc.Input, "connection_string_wo")
		valid := len(errors) == 0

		if tc.Valid != valid {
			t.Fatalf("expected %t but got %t for input %q", tc.Valid, valid, tc.Input)
		}
	}
}
