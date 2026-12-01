// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"bytes"
	"fmt"
	"log"
	"regexp"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachines"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2025-04-01/virtualmachinescalesets"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func SSHKeysSchemaVM() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeSet,
		Optional: true,
		ForceNew: true,
		Set:      SSHKeySchemaHash,
		ConflictsWith: []string{
			"os_managed_disk_id",
		},
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"public_key": {
					Description:      "The Public Key which should be used for authentication, which needs to be in `ssh-rsa` format with at least 2048-bit or in `ssh-ed25519` format.",
					Type:             pluginsdk.TypeString,
					Required:         true,
					ForceNew:         true,
					ValidateFunc:     validate.SSHKey,
					DiffSuppressFunc: suppress.SSHKey,
				},

				"username": {
					Description:  "The Username for which this Public SSH Key should be configured.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
		},
	}
}

func SSHKeysSchema(isVirtualMachine bool) *pluginsdk.Schema {
	// the SSH Keys for a Virtual Machine cannot be changed once provisioned:
	// Code="PropertyChangeNotAllowed" Message="Changing property 'linuxConfiguration.ssh.publicKeys' is not allowed."

	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeSet,
		Optional: true,
		ForceNew: isVirtualMachine,
		Set:      SSHKeySchemaHash,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"public_key": {
					Description:      "The Public Key which should be used for authentication, which needs to be in `ssh-rsa` format with at least 2048-bit or in `ssh-ed25519` format.",
					Type:             pluginsdk.TypeString,
					Required:         true,
					ForceNew:         isVirtualMachine,
					ValidateFunc:     validate.SSHKey,
					DiffSuppressFunc: suppress.SSHKey,
				},

				"username": {
					Description:  "The Username for which this Public SSH Key should be configured.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ForceNew:     isVirtualMachine,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
		},
	}
}

func ExpandSSHKeys(input []any) []virtualmachines.SshPublicKey {
	output := make([]virtualmachines.SshPublicKey, 0)

	for _, v := range input {
		raw := v.(map[string]any)

		username := raw["username"].(string)
		output = append(output, virtualmachines.SshPublicKey{
			KeyData: pointer.To(raw["public_key"].(string)),
			Path:    pointer.To(FormatUsernameForAuthorizedKeysPath(username)),
		})
	}

	return output
}

func ExpandSSHKeysVMSS(input []any) []virtualmachinescalesets.SshPublicKey {
	output := make([]virtualmachinescalesets.SshPublicKey, 0)

	for _, v := range input {
		raw := v.(map[string]any)

		username := raw["username"].(string)
		output = append(output, virtualmachinescalesets.SshPublicKey{
			KeyData: pointer.To(raw["public_key"].(string)),
			Path:    pointer.To(FormatUsernameForAuthorizedKeysPath(username)),
		})
	}

	return output
}

func FlattenSSHKeys(input *virtualmachines.SshConfiguration) (*[]any, error) {
	if input == nil || input.PublicKeys == nil {
		return &[]any{}, nil
	}

	output := make([]any, 0)
	for _, v := range *input.PublicKeys {
		if v.KeyData == nil || v.Path == nil {
			continue
		}

		username := ParseUsernameFromAuthorizedKeysPath(*v.Path)
		if username == nil {
			return nil, fmt.Errorf("parsing username from `%s`", *v.Path)
		}

		output = append(output, map[string]any{
			"public_key": *v.KeyData,
			"username":   *username,
		})
	}

	return &output, nil
}

func FlattenSSHKeysVMSS(input *virtualmachinescalesets.SshConfiguration) (*[]any, error) {
	if input == nil || input.PublicKeys == nil {
		return &[]any{}, nil
	}

	output := make([]any, 0)
	for _, v := range *input.PublicKeys {
		if v.KeyData == nil || v.Path == nil {
			continue
		}

		username := ParseUsernameFromAuthorizedKeysPath(*v.Path)
		if username == nil {
			return nil, fmt.Errorf("parsing username from `%s`", *v.Path)
		}

		output = append(output, map[string]any{
			"public_key": *v.KeyData,
			"username":   *username,
		})
	}

	return &output, nil
}

// formatUsernameForAuthorizedKeysPath returns the path to the authorized keys file
// for the specified username
func FormatUsernameForAuthorizedKeysPath(username string) string {
	return fmt.Sprintf("/home/%s/.ssh/authorized_keys", username)
}

// parseUsernameFromAuthorizedKeysPath parses the username out of the authorized keys
// path returned from the Azure API
func ParseUsernameFromAuthorizedKeysPath(input string) *string {
	// the Azure VM agent hard-codes this to `/home/username/.ssh/authorized_keys`
	// as such we can hard-code this for a better UX
	r := regexp.MustCompile("(/home/)+(?P<username>.*?)(/.ssh/authorized_keys)+")

	keys := r.SubexpNames()
	values := r.FindStringSubmatch(input)

	if values == nil {
		return nil
	}

	for i, k := range keys {
		if k == "username" {
			return pointer.To(values[i])
		}
	}

	return nil
}

func SSHKeySchemaHash(v any) int {
	var buf bytes.Buffer

	if m, ok := v.(map[string]any); ok {
		normalisedKey, err := suppress.NormalizeSSHKey(m["public_key"].(string))
		if err != nil {
			log.Printf("[DEBUG] error normalising ssh key %q: %+v", m["public_key"].(string), err)
		}
		fmt.Fprintf(&buf, "%s-", *normalisedKey)
		fmt.Fprintf(&buf, "%s", m["username"])
	}

	return pluginsdk.HashString(buf.String())
}
