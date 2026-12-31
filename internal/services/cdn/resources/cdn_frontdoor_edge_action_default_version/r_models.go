// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

type EdgeActionDefaultVersionModel struct {
	CdnFrontDoorEdgeActionId                 string `tfschema:"cdn_frontdoor_edge_action_id"`
	CdnFrontDoorEdgeActionVersionId          string `tfschema:"cdn_frontdoor_edge_action_version_id"`
	CdnFrontDoorEdgeActionVersionIdOnDestroy string `tfschema:"cdn_frontdoor_edge_action_version_id_on_destroy"`
}

func (Resource) ModelObject() any {
	return &EdgeActionDefaultVersionModel{}
}
