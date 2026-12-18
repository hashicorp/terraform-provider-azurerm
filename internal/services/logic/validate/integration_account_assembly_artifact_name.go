// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func IntegrationAccountAssemblyArtifactName() pluginsdk.SchemaValidateFunc {
	return validation.All(
		validation.StringLenBetween(0, 80),
		validation.StringMatch(`^[A-Za-z0-9-().]+$`, "contains only letters, numbers, dots, parentheses and hyphens"),
	)
}
