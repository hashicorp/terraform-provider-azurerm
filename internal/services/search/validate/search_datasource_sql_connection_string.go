// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"strings"
)

func SearchDatasourceSqlConnectionString(v any, k string) (warnings []string, errors []error) {
	value := v.(string)
	if value == "" {
		errors = append(errors, fmt.Errorf("`%s` must not be empty", k))
		return warnings, errors
	}

	normalized := strings.ToLower(value)
	hasDatabase := strings.Contains(normalized, "database=") || strings.Contains(normalized, "initial catalog=")
	isManagedIdentity := strings.Contains(normalized, "resourceid=") && hasDatabase
	isAdoNet := (strings.Contains(normalized, "server=") || strings.Contains(normalized, "data source=")) && hasDatabase

	if !isManagedIdentity && !isAdoNet {
		errors = append(errors, fmt.Errorf("`%s` must be in one of the following formats: "+
			"`Server=tcp:<server>.database.windows.net,1433;Database=<database>;User ID=<user>;Password=<password>;Trusted_Connection=False;Encrypt=True;Connection Timeout=30;` or "+
			"`Initial Catalog=<database>;ResourceId=/subscriptions/<subscriptionId>/resourceGroups/<resourceGroupName>/providers/Microsoft.Sql/servers/<serverName>/;`", k))
	}

	return warnings, errors
}
