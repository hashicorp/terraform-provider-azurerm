// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package storagemover

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storagemover/2025-07-01/endpoints"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storagemover/2025-07-01/storagemovers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	storagemoverclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storagemover/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

//go:generate go run ../../tools/generator-tests resourceidentity -resource-name storage_mover_smb_mount_endpoint -service-package-name storagemover -properties "name" -compare-values "subscription_id:storage_mover_id,resource_group_name:storage_mover_id,storage_mover_name:storage_mover_id"

type StorageMoverSmbMountEndpointModel struct {
	Name                     string `tfschema:"name"`
	StorageMoverId           string `tfschema:"storage_mover_id"`
	Host                     string `tfschema:"host"`
	ShareName                string `tfschema:"share_name"`
	Description              string `tfschema:"description"`
	PasswordKeyVaultSecretId string `tfschema:"password_key_vault_secret_id"`
	UsernameKeyVaultSecretId string `tfschema:"username_key_vault_secret_id"`
}

type StorageMoverSmbMountEndpointResource struct{}

var (
	_ sdk.ResourceWithUpdate         = StorageMoverSmbMountEndpointResource{}
	_ sdk.ResourceWithIdentity       = StorageMoverSmbMountEndpointResource{}
	_ sdk.ResourceWithCustomImporter = StorageMoverSmbMountEndpointResource{}
)

func (r StorageMoverSmbMountEndpointResource) ResourceType() string {
	return "azurerm_storage_mover_smb_mount_endpoint"
}

func (r StorageMoverSmbMountEndpointResource) ModelObject() any {
	return &StorageMoverSmbMountEndpointModel{}
}

func (r StorageMoverSmbMountEndpointResource) Identity() resourceids.ResourceId {
	return &endpoints.EndpointId{}
}

func (r StorageMoverSmbMountEndpointResource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return endpoints.ValidateEndpointID
}

func (r StorageMoverSmbMountEndpointResource) CustomImporter() sdk.ResourceRunFunc {
	return r.Read().Func
}

func (r StorageMoverSmbMountEndpointResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[0-9a-zA-Z][-_0-9a-zA-Z]{0,63}$`),
				`The name must be between 1 and 64 characters in length, begin with a letter or number, and may contain letters, numbers, dashes and underscore.`,
			),
		},

		"storage_mover_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: storagemovers.ValidateStorageMoverID,
		},

		"host": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
			ValidateFunc: validation.Any(
				validation.IsIPv4Address,
				validation.StringMatch(
					regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?$`),
					"Host must be a valid IPv4 address or hostname/FQDN (letters, numbers, dots, hyphens only).",
				),
			),
		},

		"share_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
			ValidateFunc: validation.All(
				validation.StringLenBetween(1, 80),
				validation.StringMatch(
					regexp.MustCompile(`^[^\\/\[\]:<> +=;,*?\x00-\x1f\x7f]+$`),
					"Share name must be 1-80 characters and cannot contain spaces, \\ / [ ] : < > + = ; , * ? or control characters.",
				),
			),
		},

		"description": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(0, 1024),
		},

		"password_key_vault_secret_id": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Sensitive:    true,
			ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeAny, keyvault.NestedItemTypeSecret),
			RequiredWith: []string{"username_key_vault_secret_id"},
		},

		"username_key_vault_secret_id": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeVersionless, keyvault.NestedItemTypeSecret),
			RequiredWith: []string{"password_key_vault_secret_id"},
		},
	}
}

func (r StorageMoverSmbMountEndpointResource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (r StorageMoverSmbMountEndpointResource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model StorageMoverSmbMountEndpointModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			client := storagemoverclient.From(metadata.Client).EndpointsClient
			storageMoverId, err := storagemovers.ParseStorageMoverID(model.StorageMoverId)
			if err != nil {
				return err
			}

			id := endpoints.NewEndpointID(storageMoverId.SubscriptionId, storageMoverId.ResourceGroupName, storageMoverId.StorageMoverName, model.Name)
			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			endpointProperties := endpoints.SmbMountEndpointProperties{
				Host:      model.Host,
				ShareName: model.ShareName,
			}

			if model.UsernameKeyVaultSecretId != "" || model.PasswordKeyVaultSecretId != "" {
				if model.UsernameKeyVaultSecretId == "" || model.PasswordKeyVaultSecretId == "" {
					return errors.New("both `username_key_vault_secret_id` and `password_key_vault_secret_id` must be specified together when configuring SMB mount endpoint credentials")
				}
				endpointProperties.Credentials = &endpoints.AzureKeyVaultSmbCredentials{
					Type:        endpoints.CredentialTypeAzureKeyVaultSmb,
					UsernameUri: pointer.To(model.UsernameKeyVaultSecretId),
					PasswordUri: pointer.To(model.PasswordKeyVaultSecretId),
				}
			}

			if model.Description != "" {
				endpointProperties.Description = pointer.To(model.Description)
			}

			properties := endpoints.Endpoint{
				Properties: endpointProperties,
			}

			if _, err := client.CreateOrUpdate(ctx, id, properties); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
				return err
			}
			return nil
		},
	}
}

func (r StorageMoverSmbMountEndpointResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := storagemoverclient.From(metadata.Client).EndpointsClient

			id, err := endpoints.ParseEndpointID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var model StorageMoverSmbMountEndpointModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			properties := resp.Model
			if err := r.checkEndpointType(*id, properties); err != nil {
				return err
			}

			if v, ok := properties.Properties.(endpoints.SmbMountEndpointProperties); ok {
				if metadata.ResourceData.HasChange("description") {
					v.Description = pointer.To(model.Description)
				}

				if metadata.ResourceData.HasChanges("username_key_vault_secret_id", "password_key_vault_secret_id") {
					bothSet := model.UsernameKeyVaultSecretId != "" && model.PasswordKeyVaultSecretId != ""
					bothEmpty := model.UsernameKeyVaultSecretId == "" && model.PasswordKeyVaultSecretId == ""
					switch {
					case bothSet:
						v.Credentials = &endpoints.AzureKeyVaultSmbCredentials{
							Type:        endpoints.CredentialTypeAzureKeyVaultSmb,
							UsernameUri: pointer.To(model.UsernameKeyVaultSecretId),
							PasswordUri: pointer.To(model.PasswordKeyVaultSecretId),
						}
					case bothEmpty:
						v.Credentials = nil
					default:
						return errors.New("both `username_key_vault_secret_id` and `password_key_vault_secret_id` must be specified together")
					}
				}

				properties.Properties = v
			}

			if _, err := client.CreateOrUpdate(ctx, *id, *properties); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}

func (r StorageMoverSmbMountEndpointResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := storagemoverclient.From(metadata.Client).EndpointsClient

			id, err := endpoints.ParseEndpointID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}

				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			return r.flatten(metadata, id, resp.Model)
		},
	}
}

func (r StorageMoverSmbMountEndpointResource) flatten(metadata sdk.ResourceMetaData, id *endpoints.EndpointId, model *endpoints.Endpoint) error {
	if err := r.checkEndpointType(*id, model); err != nil {
		return err
	}

	state := StorageMoverSmbMountEndpointModel{
		Name:           id.EndpointName,
		StorageMoverId: storagemovers.NewStorageMoverID(id.SubscriptionId, id.ResourceGroupName, id.StorageMoverName).ID(),
	}

	if model != nil {
		if v, ok := model.Properties.(endpoints.SmbMountEndpointProperties); ok {
			state.Host = v.Host
			state.ShareName = v.ShareName

			if v.Credentials != nil {
				state.UsernameKeyVaultSecretId = pointer.From(v.Credentials.UsernameUri)
				state.PasswordKeyVaultSecretId = pointer.From(v.Credentials.PasswordUri)
			}
			state.Description = pointer.From(v.Description)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func (r StorageMoverSmbMountEndpointResource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := storagemoverclient.From(metadata.Client).EndpointsClient

			id, err := endpoints.ParseEndpointID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return nil
				}
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			if err := r.checkEndpointType(*id, existing.Model); err != nil {
				return err
			}

			if err := client.DeleteThenPoll(ctx, *id); err != nil {
				return fmt.Errorf("deleting %s: %+v", id, err)
			}

			return nil
		},
	}
}

func (r StorageMoverSmbMountEndpointResource) checkEndpointType(id endpoints.EndpointId, model *endpoints.Endpoint) error {
	if model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}
	if _, ok := model.Properties.(endpoints.SmbMountEndpointProperties); !ok {
		return fmt.Errorf("retrieving %s: expected an SMB Mount endpoint, got %T", id, model.Properties)
	}
	return nil
}
