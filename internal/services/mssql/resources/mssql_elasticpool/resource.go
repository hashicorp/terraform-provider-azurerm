// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_elasticpool

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity

type Resource struct{}

var (
	_ sdk.ResourceWithUpdate        = Resource{}
	_ sdk.ResourceWithCustomizeDiff = Resource{}
	_ sdk.ResourceWithIdentity      = Resource{}
)

func (r Resource) ResourceType() string {
	return "azurerm_mssql_elasticpool"
}

func (r Resource) Description() string {
	return "Allows you to manage an Azure SQL Elastic Pool."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return commonids.ValidateSqlElasticPoolID
}

func (r Resource) Identity() resourceids.ResourceId {
	return &commonids.SqlElasticPoolId{}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff
			if err := helpers.MSSQLElasticPoolValidateSKU(diff); err != nil {
				return err
			}

			if v, ok := diff.GetOk("high_availability_replica_count"); ok && v.(int) > 0 {
				skuRaw := diff.Get("sku").([]any)
				if len(skuRaw) > 0 {
					sku := skuRaw[0].(map[string]any)
					tier := sku["tier"].(string)
					if !strings.EqualFold(tier, "Hyperscale") {
						return fmt.Errorf("`high_availability_replica_count` can only be set when `sku.tier` is `Hyperscale`, got %q", tier)
					}
				}
			}

			// enclave_type cannot be removed once it has been set
			// but can be changed between VBS and Default
			if oldVal, newVal := diff.GetChange("enclave_type"); diff.NewValueKnown("enclave_type") && oldVal.(string) != "" && newVal.(string) == "" {
				if err := diff.ForceNew("enclave_type"); err != nil {
					return err
				}
			}

			return nil
		},
	}
}
