// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_service

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func SchemaConfigServerHttpBasicAuth(conflictsWith ...string) *pluginsdk.Schema {
	s := &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"username": {
					Description:  "The username that's used to access the Git repository server, required when the Git repository server supports HTTP Basic Authentication.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"password": {
					Description: "The password used to access the Git repository server, required when the Git repository server supports HTTP Basic Authentication.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					Sensitive:   true,
				},
			},
		},
	}
	if len(conflictsWith) > 0 {
		s.ConflictsWith = conflictsWith
	}
	return s
}

func SchemaConfigServerSSHAuth(conflictsWith ...string) *pluginsdk.Schema {
	s := &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"private_key": {
					Description:  "The SSH private key to access the Git repository, required when the URI starts with `git@` or `ssh://`.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"host_key": {
					Description:  "The host key of the Git repository server, should not include the algorithm prefix as covered by `host-key-algorithm`.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"host_key_algorithm": {
					Description: "The host key algorithm. Required only if `host-key` exists.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						"ssh-dss",
						"ssh-rsa",
						"ecdsa-sha2-nistp256",
						"ecdsa-sha2-nistp384",
						"ecdsa-sha2-nistp521",
					}, false),
				},

				"strict_host_key_checking_enabled": {
					Description: "Whether the Config Server instance will fail to start if the host_key does not match.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true,
				},
			},
		},
	}

	if len(conflictsWith) > 0 {
		s.ConflictsWith = conflictsWith
	}
	return s
}

func DataSourceSchemaConfigServerHttpBasicAuth() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"username": {
					Description: "The username used to access the HTTP Basic Authentication Git repository server.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
				"password": {
					Description: "The password used to access the HTTP Basic Authentication Git repository server.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},
			},
		},
	}
}

func DataSourceSchemaConfigServerSSHAuth() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"private_key": {
					Description: "The SSH private key to access the Git repository, needed when the URI starts with `git@` or `ssh://`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},
				"host_key": {
					Description: "The host key of the Git repository server.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},
				"host_key_algorithm": {
					Description: "The host key algorithm.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
				"strict_host_key_checking_enabled": {
					Description: "Whether the Config Server instance will fail to start if the host_key does not match.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},
			},
		},
	}
}
