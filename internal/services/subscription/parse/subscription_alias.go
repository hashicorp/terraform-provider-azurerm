// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"fmt"
	"regexp"
)

type SubscriptionAliasId struct {
	Name string
}

func SubscriptionAliasID(input string) (*SubscriptionAliasId, error) {
	groups := regexp.MustCompile(`^/providers/Microsoft.Subscription/aliases/([^/]+)$`).FindStringSubmatch(input)
	if len(groups) != 2 {
		return nil, fmt.Errorf("cannot parse resource id: `%s`", input)
	}

	return &SubscriptionAliasId{
		Name: groups[1],
	}, nil
}
