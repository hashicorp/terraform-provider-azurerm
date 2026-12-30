// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package suppress

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ListOrder is a DiffSuppressFunc intended to temporarily avoid breaking changes when moving from TypeSet to TypeList for lists that are not ordered but TF would otherwise detect as a change.
// It should not be used in any other case and should be removed from any schema it is present in at a Major version as a breaking change notification.
func ListOrder(key, old, new string, d *schema.ResourceData) bool { //nolint:deadcode // kept for resources to use
	// Taken from https://github.com/hashicorp/terraform-plugin-sdk/issues/477#issuecomment-1238807249
	// For a list, the key is path to the element, rather than the list.
	// E.g. "node_groups.2.ips.0"
	lastDotIndex := strings.LastIndex(key, ".")
	if lastDotIndex != -1 {
		key = key[:lastDotIndex]
	}

	oldData, newData := d.GetChange(key)
	if oldData == nil || newData == nil {
		return false
	}

	sOld := make([]string, len(oldData.([]any)))
	sNew := make([]string, len(newData.([]any)))

	for i, v := range oldData.([]any) {
		sOld[i] = fmt.Sprint(v)
	}

	for i, v := range newData.([]any) {
		sNew[i] = fmt.Sprint(v)
	}

	return stringSlicesAreEqual(sOld, sNew)
}

func stringSlicesAreEqual(a []string, b []string) bool {
	sort.Strings(a)
	sort.Strings(b)

	return reflect.DeepEqual(a, b)
}
