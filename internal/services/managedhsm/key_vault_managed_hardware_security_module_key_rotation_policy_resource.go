// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managedhsm

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	managedhsmclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/custompollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/kermit/sdk/keyvault/7.4/keyvault"
)

type KeyVaultMHSMKeyRotationPolicyResource struct{}

var _ sdk.ResourceWithUpdate = KeyVaultMHSMKeyRotationPolicyResource{}

func (r KeyVaultMHSMKeyRotationPolicyResource) ModelObject() any {
	return &MHSMKeyRotationPolicyResourceSchema{}
}

type MHSMKeyRotationPolicyResourceSchema struct {
	ManagedHSMKeyID   string `tfschema:"managed_hsm_key_id"`
	ExpireAfter       string `tfschema:"expire_after"`
	TimeAfterCreation string `tfschema:"time_after_creation"`
	TimeBeforeExpiry  string `tfschema:"time_before_expiry"`
}

func (r KeyVaultMHSMKeyRotationPolicyResource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return validate.ManagedHSMDataPlaneVersionlessKeyID
}

func (r KeyVaultMHSMKeyRotationPolicyResource) ResourceType() string {
	return "azurerm_key_vault_managed_hardware_security_module_key_rotation_policy"
}

func (r KeyVaultMHSMKeyRotationPolicyResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"managed_hsm_key_id": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"expire_after": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.ISO8601DurationBetween("P28D", "P100Y"),
		},

		// notify not supported in HSM Key, only rotate is supported
		"time_after_creation": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.ISO8601DurationBetween("P28D", "P100Y"),
			ExactlyOneOf: []string{
				"time_after_creation",
				"time_before_expiry",
			},
		},

		"time_before_expiry": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.ISO8601Duration,
			ExactlyOneOf: []string{
				"time_after_creation",
				"time_before_expiry",
			},
		},
	}
}

func (r KeyVaultMHSMKeyRotationPolicyResource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (r KeyVaultMHSMKeyRotationPolicyResource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := managedhsmclient.From(metadata.Client).DataPlaneKeysClient
			domainSuffix, ok := account.From(metadata.Client).Environment.ManagedHSM.DomainSuffix()
			if !ok {
				return fmt.Errorf("could not determine Managed HSM domain suffix for environment `%s`", account.From(metadata.Client).Environment.Name)
			}

			var config MHSMKeyRotationPolicyResourceSchema
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			keyID, err := parse.ManagedHSMDataPlaneVersionlessKeyID(config.ManagedHSMKeyID, domainSuffix)
			if err != nil {
				return fmt.Errorf("parsing Managed HSM Key ID: %+v", err)
			}

			if _, err = client.GetKey(ctx, keyID.BaseUri(), keyID.KeyName, ""); err != nil {
				return fmt.Errorf("checking for the presence of an existing %s: %+v", keyID, err)
			}

			// check key has rotation policy
			respPolicy, err := client.GetKeyRotationPolicy(ctx, keyID.BaseUri(), keyID.KeyName)
			if err != nil {
				switch {
				case response.WasForbidden(respPolicy.Response.Response):
					// If client is not authorized to access the policy:
					return fmt.Errorf("current client lacks permissions to read Key Rotation Policy for Key %q: %+v", keyID, err)

				case response.WasNotFound(respPolicy.Response.Response):
					break
				default:
					return err
				}
			}

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				if respPolicy.Attributes != nil && respPolicy.Attributes.ExpiryTime != nil {
					if respPolicy.LifetimeActions != nil && len(*respPolicy.LifetimeActions) > 0 {
						return metadata.ResourceRequiresImport(r.ResourceType(), keyID)
					}
				}
			}

			if _, err := client.UpdateKeyRotationPolicy(ctx, keyID.BaseUri(), keyID.KeyName, expandKeyRotationPolicy(config)); err != nil {
				return fmt.Errorf("creating HSM Key Rotation Policy for Key %q: %+v", keyID, err)
			}

			metadata.SetID(keyID)
			return nil
		},
	}
}

func (r KeyVaultMHSMKeyRotationPolicyResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := managedhsmclient.From(metadata.Client).DataPlaneKeysClient
			domainSuffix, ok := account.From(metadata.Client).Environment.ManagedHSM.DomainSuffix()
			if !ok {
				return fmt.Errorf("could not determine Managed HSM domain suffix for environment `%s`", account.From(metadata.Client).Environment.Name)
			}

			id, err := parse.ManagedHSMDataPlaneVersionlessKeyID(metadata.ResourceData.Id(), domainSuffix)
			if err != nil {
				return err
			}

			resp, err := client.GetKeyRotationPolicy(ctx, id.BaseUri(), id.KeyName)
			if err != nil {
				if response.WasNotFound(resp.Response.Response) {
					return metadata.MarkAsGone(*id)
				}
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			schema := flattenKeyRotationPolicy(resp)
			schema.ManagedHSMKeyID = id.ID()

			return metadata.Encode(&schema)
		},
	}
}

func (r KeyVaultMHSMKeyRotationPolicyResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := managedhsmclient.From(metadata.Client).DataPlaneRoleAssignmentsClient
			domainSuffix, ok := account.From(metadata.Client).Environment.ManagedHSM.DomainSuffix()
			if !ok {
				return fmt.Errorf("could not determine Managed HSM domain suffix for environment `%s`", account.From(metadata.Client).Environment.Name)
			}

			var config MHSMKeyRotationPolicyResourceSchema
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id, err := parse.ManagedHSMDataPlaneVersionlessKeyID(metadata.ResourceData.Id(), domainSuffix)
			if err != nil {
				return err
			}

			resp, err := client.UpdateKeyRotationPolicy(ctx, id.BaseUri(), id.KeyName, expandKeyRotationPolicy(config))
			if err != nil {
				return fmt.Errorf("updating HSM Key Rotation Policy for Key %q: %+v", id, err)
			}

			// Managed HSM serves the data plane from multiple partitions; a read immediately after an update
			// may be routed to a stale replica, so we poll until the read-back `updated` timestamp matches
			// the write response to ensure consistency before the framework performs its read
			if resp.Attributes != nil && resp.Attributes.Updated != nil {
				pollerType := custompollers.NewKeyRotationPolicyUpdatePoller(managedhsmclient.From(metadata.Client).DataPlaneKeysClient, id.BaseUri(), id.KeyName, *resp.Attributes.Updated)
				poller := pollers.NewPoller(pollerType, 5*time.Second, pollers.DefaultNumberOfDroppedConnectionsToAllow)
				if err := poller.PollUntilDone(ctx); err != nil {
					return fmt.Errorf("waiting for key rotation policy for %q to propagate: %+v", id, err)
				}
			}

			return nil
		},
	}
}

func (r KeyVaultMHSMKeyRotationPolicyResource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := managedhsmclient.From(metadata.Client).DataPlaneKeysClient

			domainSuffix, ok := account.From(metadata.Client).Environment.ManagedHSM.DomainSuffix()
			if !ok {
				return fmt.Errorf("could not determine Managed HSM domain suffix for environment `%s`", account.From(metadata.Client).Environment.Name)
			}

			id, err := parse.ManagedHSMDataPlaneVersionlessKeyID(metadata.ResourceData.Id(), domainSuffix)
			if err != nil {
				return err
			}

			// setting a blank policy to delete the existing policy
			if _, err := client.UpdateKeyRotationPolicy(ctx, id.BaseUri(), id.KeyName, keyvault.KeyRotationPolicy{
				LifetimeActions: pointer.To([]keyvault.LifetimeActions{}),
				Attributes:      &keyvault.KeyRotationPolicyAttributes{},
			}); err != nil {
				return fmt.Errorf("deleting HSM Key Rotation Policy for Key %q: %+v", id, err)
			}

			return nil
		},
	}
}

func expandKeyRotationPolicy(policy MHSMKeyRotationPolicyResourceSchema) keyvault.KeyRotationPolicy {
	var expiryTime *string // = nil // needs to be set to nil if not set
	if policy.ExpireAfter != "" {
		expiryTime = pointer.To(policy.ExpireAfter)
	}

	lifetimeActions := make([]keyvault.LifetimeActions, 0)

	lifetimeActionRotate := keyvault.LifetimeActions{
		Action: &keyvault.LifetimeActionsType{
			Type: keyvault.ActionTypeRotate,
		},
		Trigger: &keyvault.LifetimeActionsTrigger{},
	}

	if policy.TimeAfterCreation != "" {
		lifetimeActionRotate.Trigger.TimeAfterCreate = pointer.To(policy.TimeAfterCreation)
		lifetimeActions = append(lifetimeActions, lifetimeActionRotate)
	} else if policy.TimeBeforeExpiry != "" {
		lifetimeActionRotate.Trigger.TimeBeforeExpiry = pointer.To(policy.TimeBeforeExpiry)
		lifetimeActions = append(lifetimeActions, lifetimeActionRotate)
	}

	return keyvault.KeyRotationPolicy{
		LifetimeActions: &lifetimeActions,
		Attributes: &keyvault.KeyRotationPolicyAttributes{
			ExpiryTime: expiryTime,
		},
	}
}

func flattenKeyRotationPolicy(p keyvault.KeyRotationPolicy) MHSMKeyRotationPolicyResourceSchema {
	var res MHSMKeyRotationPolicyResourceSchema
	if p.Attributes != nil {
		res.ExpireAfter = pointer.From(p.Attributes.ExpiryTime)
	}

	if p.LifetimeActions != nil {
		for _, ltAction := range *p.LifetimeActions {
			action := ltAction.Action
			trigger := ltAction.Trigger

			if action != nil && trigger != nil {
				if strings.EqualFold(string(action.Type), string(keyvault.ActionTypeRotate)) {
					res.TimeAfterCreation = pointer.From(trigger.TimeAfterCreate)
					res.TimeBeforeExpiry = pointer.From(trigger.TimeBeforeExpiry)
				}
			}
		}
	}

	return res
}
