// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_ipv6_firewall_rule

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Azure SQL IPv6 Firewall Rule.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.All(
				validation.StringLenBetween(1, 128),
				validation.StringMatch(
					regexp.MustCompile(`^[^<>*%&:\\/?\x00-\x1f\x7f]{0,127}[^.<>*%&:\\/?\x00-\x1f\x7f]$`),
					"cannot contain `<`, `>`, `*`, `%`, `&`, `:`, `\\`, `/`, `?`, or control characters, and cannot end with a period",
				),
			),
		},

		"mssql_server_id": commonschema.ResourceIDReferenceRequiredForceNew(&commonids.SqlServerId{}, "MSSQL Server"),

		"end_ipv6_address": {
			Description:  "The ending IPv6 address to allow through the firewall for this rule.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validateIPv6Address,
		},

		"start_ipv6_address": {
			Description:  "The starting IPv6 address to allow through the firewall for this rule.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validateIPv6Address,
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff
			if !diff.NewValueKnown("start_ipv6_address") || !diff.NewValueKnown("end_ipv6_address") {
				return nil
			}

			startAddress, err := netip.ParseAddr(diff.Get("start_ipv6_address").(string))
			if err != nil {
				return fmt.Errorf("parsing `start_ipv6_address`: %+v", err)
			}

			endAddress, err := netip.ParseAddr(diff.Get("end_ipv6_address").(string))
			if err != nil {
				return fmt.Errorf("parsing `end_ipv6_address`: %+v", err)
			}

			if endAddress.Less(startAddress) {
				return errors.New("`end_ipv6_address` must be greater than or equal to `start_ipv6_address`")
			}

			return nil
		},
	}
}

func validateIPv6Address(i any, k string) (warnings []string, errs []error) {
	v, ok := i.(string)
	if !ok {
		errs = append(errs, fmt.Errorf("expected type of %q to be string", k))
		return warnings, errs
	}

	addr, err := netip.ParseAddr(v)
	if err != nil || !addr.Is6() || addr.Zone() != "" {
		errs = append(errs, fmt.Errorf("expected %q to contain a valid IPv6 address, got %q", k, v))
	}

	return warnings, errs
}
