// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import "testing"

// These unit tests verify the custom ADO.NET and managed-identity keyword parsing
// and format detection logic in SearchDatasourceSqlConnectionString.
func TestSearchDatasourceSqlConnectionString(t *testing.T) {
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
			Input: "Server=tcp:myserver.database.windows.net,1433;Database=mydb;User ID=myuser;Password=mypassword;Trusted_Connection=False;Encrypt=True;Connection Timeout=30;",
			Valid: true,
		},
		{
			Input: "Data Source=tcp:myserver.database.windows.net,1433;Initial Catalog=mydb;User ID=myuser;Password=mypassword;",
			Valid: true,
		},
		{
			Input: "Server=tcp:myserver.database.windows.net,1433;",
			Valid: false,
		},
		{
			Input: "server=tcp:myserver.database.windows.net,1433;DATABASE=mydb;User ID=myuser;Password=mypassword;",
			Valid: true,
		},
		{
			Input: "DATA SOURCE=myserver;initial catalog=mydb;User ID=myuser;Password=mypassword;",
			Valid: true,
		},
		{
			Input: "database=mydb;resourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Sql/servers/myserver/;",
			Valid: true,
		},
		{
			Input: "Server =myserver;Database=mydb;",
			Valid: false,
		},
		{
			Input: "Initial Catalog=mydb;ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Sql/servers/myserver/;",
			Valid: true,
		},
		{
			Input: "Database=mydb;ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Sql/servers/myserver/;",
			Valid: true,
		},
		{
			Input: "ResourceId=/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Sql/servers/myserver/;",
			Valid: false,
		},
	}

	for _, tc := range cases {
		_, errors := SearchDatasourceSqlConnectionString(tc.Input, "connection_string")
		valid := len(errors) == 0

		if tc.Valid != valid {
			t.Errorf("expected %t but got %t for input %q", tc.Valid, valid, tc.Input)
		}
	}
}
