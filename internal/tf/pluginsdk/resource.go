// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package pluginsdk

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// This file is intended to provide a transition from Plugin SDKv1 to Plugin SDKv2
// without introducing a merge conflict into every PR.

type (
	Resource               = schema.Resource
	ResourceData           = schema.ResourceData
	ResourceDiff           = schema.ResourceDiff
	SchemaDiffSuppressFunc = schema.SchemaDiffSuppressFunc
	StateUpgrader          = schema.StateUpgrader
	SchemaValidateFunc     = func(any, string) ([]string, []error)
	ValueType              = schema.ValueType
)

type (
	StateChangeConf  = retry.StateChangeConf
	StateRefreshFunc = retry.StateRefreshFunc
)

type (
	DeleteFunc = schema.DeleteFunc //nolint:staticcheck

	ReadFunc   = schema.ReadFunc   //nolint:staticcheck
	UpdateFunc = schema.UpdateFunc //nolint:staticcheck
)
