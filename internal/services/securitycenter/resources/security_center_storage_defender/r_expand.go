// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package security_center_storage_defender

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/security/2025-06-01/defenderforstorage"
)

func (s Resource) expandSecurityCenterStorageDefenderMalwareScanningOnUploadFilter(input []MalwareScanningOnUploadFilterModel) *defenderforstorage.OnUploadFilters {
	if len(input) == 0 {
		return nil
	}

	onUploadFilter := &defenderforstorage.OnUploadFilters{}

	if input[0].ExcludeBlobsLargerThan > 0 {
		var excludeBlobsLargerThan any = input[0].ExcludeBlobsLargerThan
		onUploadFilter.ExcludeBlobsLargerThan = pointer.To(excludeBlobsLargerThan)
	}

	if len(input[0].ExcludeBlobsWithPrefix) > 0 {
		onUploadFilter.ExcludeBlobsWithPrefix = pointer.To(input[0].ExcludeBlobsWithPrefix)
	}

	if len(input[0].ExcludeBlobsWithSuffix) > 0 {
		onUploadFilter.ExcludeBlobsWithSuffix = pointer.To(input[0].ExcludeBlobsWithSuffix)
	}

	return onUploadFilter
}
