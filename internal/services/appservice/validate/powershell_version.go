// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-version"
)

// These dates match the Azure Functions stacks API. See
// https://learn.microsoft.com/powershell/scripting/install/powershell-support-lifecycle#powershell-end-of-support-dates.
var powerShellEndOfLifeDates = map[string]time.Time{
	"7.0": time.Date(2022, time.December, 3, 0, 0, 0, 0, time.UTC),
	"7.2": time.Date(2024, time.November, 8, 0, 0, 0, 0, time.UTC),
	"7.4": time.Date(2026, time.November, 10, 0, 0, 0, 0, time.UTC),
	"7.6": time.Date(2028, time.November, 14, 0, 0, 0, 0, time.UTC),
}

func PowerShellVersionEndOfLife(includeLinuxConsumptionNote bool, now func() time.Time) func(any, string) ([]string, []error) {
	return powerShellVersionEndOfLife(includeLinuxConsumptionNote, now, powerShellEndOfLifeDates)
}

func powerShellVersionEndOfLife(includeLinuxConsumptionNote bool, now func() time.Time, endOfLifeDates map[string]time.Time) func(any, string) ([]string, []error) {
	return func(i any, k string) ([]string, []error) {
		runtimeVersion, ok := i.(string)
		if !ok {
			return nil, []error{fmt.Errorf("expected type of %s to be string", k)}
		}

		// Azure's `~7`, shown by the provider as "7", is PowerShell 7.0.x: https://learn.microsoft.com/azure/azure-functions/functions-reference-powershell#running-local-on-a-specific-version
		if runtimeVersion == "7" {
			runtimeVersion = "7.0"
		}
		endOfLife, known := endOfLifeDates[runtimeVersion]
		if !known {
			return nil, nil
		}

		today := now().UTC()
		// Az.Functions treats equality with the end-of-life timestamp as retired.
		retired := !endOfLife.After(today)
		var message string
		if retired {
			message = fmt.Sprintf("PowerShell %s has reached end-of-life on %s and is no longer supported. Learn more: https://aka.ms/FunctionsStackUpgrade.", runtimeVersion, endOfLife.Format("January 02 2006"))
		} else {
			sixMonthsFromToday := today.AddDate(0, 6, 0)
			// .NET AddMonths clamps to the last day of the target month;
			// Go AddDate instead rolls overflowing days into the following month.
			if sixMonthsFromToday.Day() != today.Day() {
				sixMonthsFromToday = sixMonthsFromToday.AddDate(0, 0, -sixMonthsFromToday.Day())
			}
			if !endOfLife.Before(sixMonthsFromToday) {
				return nil, nil
			}
			message = fmt.Sprintf("PowerShell %s will reach end-of-life on %s and will no longer be supported. Learn more: https://aka.ms/FunctionsStackUpgrade.", runtimeVersion, endOfLife.Format("January 02 2006"))
		}

		current := version.Must(version.NewVersion(runtimeVersion))
		newest := current
		recommended := ""
		for candidate, candidateEndOfLife := range endOfLifeDates {
			candidateVersion := version.Must(version.NewVersion(candidate))
			if candidateEndOfLife.After(today) && candidateVersion.GreaterThan(newest) {
				newest = candidateVersion
				recommended = candidate
			}
		}
		if recommended != "" {
			message = fmt.Sprintf("Use PowerShell %s as %s", recommended, message)
		}
		if includeLinuxConsumptionNote && retired {
			message += " PowerShell 7.6 isn't available on Linux Consumption plans; migrate those apps to Flex Consumption."
		}
		return []string{message}, nil
	}
}
