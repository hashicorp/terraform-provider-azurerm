// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package security_center_storage_defender

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/security/2025-06-01/defenderforstorage"
)

func (s Resource) flattenSecurityCenterStorageDefenderMalwareScanningOnUploadFilter(input *defenderforstorage.OnUploadFilters) []MalwareScanningOnUploadFilterModel {
	if input == nil {
		return make([]MalwareScanningOnUploadFilterModel, 0)
	}

	malwareScanningOnUploadFilter := MalwareScanningOnUploadFilterModel{}
	if input.ExcludeBlobsLargerThan != nil {
		malwareScanningOnUploadFilter.ExcludeBlobsLargerThan = int64(pointer.From(input.ExcludeBlobsLargerThan).(float64))
	}

	if input.ExcludeBlobsWithPrefix != nil {
		malwareScanningOnUploadFilter.ExcludeBlobsWithPrefix = pointer.From(input.ExcludeBlobsWithPrefix)
	}
	if input.ExcludeBlobsWithSuffix != nil {
		malwareScanningOnUploadFilter.ExcludeBlobsWithSuffix = pointer.From(input.ExcludeBlobsWithSuffix)
	}

	return []MalwareScanningOnUploadFilterModel{malwareScanningOnUploadFilter}
}
