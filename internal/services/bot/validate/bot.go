// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func BotMSTeamsCallingWebHook() pluginsdk.SchemaValidateFunc {
	return validation.StringMatch(`(?s)^https://(.*/)?$`, "must start with `https://` and end with `/`")
}
