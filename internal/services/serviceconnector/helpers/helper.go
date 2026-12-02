// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"errors"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/servicelinker/2024-04-01/servicelinker"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type AuthInfoModel struct {
	Type           string `tfschema:"type"`
	Name           string `tfschema:"name"`
	Secret         string `tfschema:"secret"`
	ClientId       string `tfschema:"client_id"`
	PrincipalId    string `tfschema:"principal_id"`
	SubscriptionId string `tfschema:"subscription_id"`
	Certificate    string `tfschema:"certificate"`
}

type SecretStoreModel struct {
	KeyVaultId string `tfschema:"key_vault_id"`
}

type ConfigurationInfo struct {
	Action             string               `tfschema:"action"`
	ConfigurationStore []ConfigurationStore `tfschema:"configuration_store"`
}

type ConfigurationStore struct {
	AppConfigurationId string `tfschema:"app_configuration_id"`
}

type PublicNetworkSolution struct {
	Action string `tfschema:"action"`
}

func SecretStoreSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*schema.Schema{
				"key_vault_id": {
					Description:  "The Key Vault ID to store secret.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
		},
	}
}

func AuthInfoSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "The authentication info.",
		Type:        pluginsdk.TypeList,
		Required:    true,
		MaxItems:    1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*schema.Schema{
				"type": {
					Description: "The authentication type.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ForceNew:    true,
					ValidateFunc: validation.StringInSlice([]string{
						string(servicelinker.AuthTypeSecret),
						string(servicelinker.AuthTypeServicePrincipalSecret),
						string(servicelinker.AuthTypeServicePrincipalCertificate),
						string(servicelinker.AuthTypeSystemAssignedIdentity),
						string(servicelinker.AuthTypeUserAssignedIdentity),
					}, false),
				},

				"name": {
					Description:  "Username or account name for secret auth. `name` and `secret` should be either both specified or both not specified when `type` is set to `secret`.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"secret": {
					Description:  "Password or account key for secret auth. `secret` and `name` should be either both specified or both not specified when `type` is set to `secret`.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"client_id": {
					Description:  "Client ID for `userAssignedIdentity` or `servicePrincipal` auth. When `type` is set to `userAssignedIdentity`, `client_id` and `subscription_id` should be either both specified or both not specified.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"subscription_id": {
					Description:  "Subscription ID for `userAssignedIdentity`. `subscription_id` and `client_id` should be either both specified or both not specified.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"principal_id": {
					Description:  "Principal ID for `servicePrincipal` auth.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"certificate": {
					Description:  "Service Principal certificate for `servicePrincipal` auth.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
		},
	}
}

func ExpandServiceConnectorAuthInfoForCreate(input []AuthInfoModel) (servicelinker.AuthInfoBase, error) {
	if err := ValidateServiceConnectorAuthInfo(input); err != nil {
		return nil, err
	}

	if len(input) == 0 {
		return nil, nil
	}

	in := input[0]
	switch servicelinker.AuthType(in.Type) {
	case servicelinker.AuthTypeSecret:
		return servicelinker.SecretAuthInfo{
			Name: pointer.To(in.Name),
			SecretInfo: servicelinker.ValueSecretInfo{
				Value: pointer.To(in.Secret),
			},
		}, nil

	case servicelinker.AuthTypeServicePrincipalSecret:
		return servicelinker.ServicePrincipalSecretAuthInfo{
			ClientId:    in.ClientId,
			PrincipalId: in.PrincipalId,
			Secret:      in.Secret,
		}, nil

	case servicelinker.AuthTypeServicePrincipalCertificate:
		return servicelinker.ServicePrincipalCertificateAuthInfo{
			Certificate: in.Certificate,
			ClientId:    in.ClientId,
			PrincipalId: in.PrincipalId,
		}, nil

	case servicelinker.AuthTypeSystemAssignedIdentity:
		return servicelinker.SystemAssignedIdentityAuthInfo{}, nil

	case servicelinker.AuthTypeUserAssignedIdentity:
		return servicelinker.UserAssignedIdentityAuthInfo{
			ClientId:       pointer.To(in.ClientId),
			SubscriptionId: pointer.To(in.SubscriptionId),
		}, nil
	}

	return nil, fmt.Errorf("unrecognised authentication type: %q", in.Type)
}

func ExpandServiceConnectorAuthInfoForUpdate(input []AuthInfoModel) (servicelinker.AuthInfoBase, error) {
	if err := ValidateServiceConnectorAuthInfo(input); err != nil {
		return nil, err
	}

	if len(input) == 0 {
		return nil, nil
	}

	in := input[0]
	switch servicelinker.AuthType(in.Type) {
	case servicelinker.AuthTypeSecret:
		return servicelinker.SecretAuthInfo{
			Name: pointer.To(in.Name),
			SecretInfo: servicelinker.ValueSecretInfo{
				Value: pointer.To(in.Secret),
			},
		}, nil

	case servicelinker.AuthTypeServicePrincipalSecret:
		return servicelinker.ServicePrincipalSecretAuthInfo{
			ClientId:    in.ClientId,
			PrincipalId: in.PrincipalId,
			Secret:      in.Secret,
		}, nil

	case servicelinker.AuthTypeServicePrincipalCertificate:
		return servicelinker.ServicePrincipalCertificateAuthInfo{
			Certificate: in.Certificate,
			ClientId:    in.ClientId,
			PrincipalId: in.PrincipalId,
		}, nil

	case servicelinker.AuthTypeSystemAssignedIdentity:
		return servicelinker.SystemAssignedIdentityAuthInfo{}, nil

	case servicelinker.AuthTypeUserAssignedIdentity:
		return servicelinker.UserAssignedIdentityAuthInfo{
			ClientId:       pointer.To(in.ClientId),
			SubscriptionId: pointer.To(in.SubscriptionId),
		}, nil
	}

	return nil, fmt.Errorf("unrecognised authentication type: %q", in.Type)
}

func ValidateServiceConnectorAuthInfo(input []AuthInfoModel) error {
	if len(input) > 0 {
		authInfo := input[0]
		switch servicelinker.AuthType(authInfo.Type) {
		case servicelinker.AuthTypeSecret:
			if authInfo.ClientId != "" {
				return errors.New("`client_id` cannot be set when `type` is set to `Secret`")
			}
			if authInfo.SubscriptionId != "" {
				return errors.New("`subscription_id` cannot be set when `type` is set to `Secret`")
			}
			if authInfo.PrincipalId != "" {
				return errors.New("`principal_id` cannot be set when `type` is set to `Secret`")
			}
			if authInfo.Certificate != "" {
				return errors.New("`certificate` cannot be set when `type` is set to `Secret`")
			}
			if authInfo.Name != "" && authInfo.Secret == "" {
				return errors.New("`name` cannot be set when `secret` is empty")
			}
			if authInfo.Name == "" && authInfo.Secret != "" {
				return errors.New("`secret` cannot be set when `name` is empty")
			}

		case servicelinker.AuthTypeSystemAssignedIdentity:
			if authInfo.Name != "" || authInfo.Secret != "" || authInfo.ClientId != "" || authInfo.SubscriptionId != "" || authInfo.PrincipalId != "" || authInfo.Certificate != "" {
				return errors.New("no other authentication parameters should be set when `type` is set to `SystemIdentity`")
			}

		case servicelinker.AuthTypeServicePrincipalSecret:
			if authInfo.ClientId == "" {
				return errors.New("`client_id` must be specified when `type` is set to `ServicePrincipal`")
			}
			if authInfo.PrincipalId == "" {
				return errors.New("`principal_id` must be specified when `type` is set to `ServicePrincipal`")
			}
			if authInfo.Secret == "" {
				return errors.New("`secret` must be specified when `type` is set to `ServicePrincipal`")
			}
			if authInfo.SubscriptionId != "" {
				return errors.New("`subscription_id` cannot be set when `type` is set to `ServicePrincipal`")
			}
			if authInfo.Name != "" {
				return errors.New("`name` cannot be set when `type` is set to `ServicePrincipal`")
			}
			if authInfo.Certificate != "" {
				return errors.New("`certificate` cannot be set when `type` is set to `ServicePrincipal`")
			}

		case servicelinker.AuthTypeServicePrincipalCertificate:
			if authInfo.ClientId == "" {
				return errors.New("`client_id` must be specified when `type` is set to `ServicePrincipalCertificate`")
			}
			if authInfo.PrincipalId == "" {
				return errors.New("`principal_id` must be specified when `type` is set to `ServicePrincipalCertificate`")
			}
			if authInfo.Certificate == "" {
				return errors.New("`certificate` must be specified when `type` is set to `ServicePrincipalCertificate`")
			}
			if authInfo.SubscriptionId != "" {
				return errors.New("`subscription_id` cannot be set when `type` is set to `ServicePrincipalCertificate`")
			}
			if authInfo.Name != "" {
				return errors.New("`name` cannot be set when `type` is set to `ServicePrincipalCertificate`")
			}
			if authInfo.Secret != "" {
				return errors.New("`secret` cannot be set when `type` is set to `ServicePrincipalCertificate`")
			}

		case servicelinker.AuthTypeUserAssignedIdentity:
			if authInfo.PrincipalId != "" {
				return errors.New("`principal_id` cannot be set when `type` is set to `UserIdentity`")
			}
			if authInfo.Certificate != "" {
				return errors.New("`certificate` cannot be set when `type` is set to `UserIdentity`")
			}
			if authInfo.Name != "" {
				return errors.New("`name` cannot be set when `type` is set to `UserIdentity`")
			}
			if authInfo.Secret != "" {
				return errors.New("`secret` cannot be set when `type` is set to `UserIdentity`")
			}
			if authInfo.ClientId == "" && authInfo.SubscriptionId != "" {
				return errors.New("`subscription_id` cannot be set when `client_id` is empty")
			}
			if authInfo.ClientId != "" && authInfo.SubscriptionId == "" {
				return errors.New("`client_id` cannot be set when `subscription_id` is empty")
			}
		}
	}

	return nil
}

func ExpandSecretStore(input []SecretStoreModel) *servicelinker.SecretStore {
	if len(input) == 0 {
		return nil
	}
	v := input[0]

	keyVaultId := v.KeyVaultId
	return &servicelinker.SecretStore{
		KeyVaultId: pointer.To(keyVaultId),
	}
}

func ExpandConfigurationInfo(input []ConfigurationInfo) *servicelinker.ConfigurationInfo {
	if len(input) == 0 {
		return nil
	}
	v := input[0]
	action := servicelinker.ActionType(v.Action)
	configurationStore := expandConfigurationStore(v.ConfigurationStore)

	return &servicelinker.ConfigurationInfo{
		Action:             pointer.To(action),
		ConfigurationStore: configurationStore,
	}
}

func expandConfigurationStore(input []ConfigurationStore) *servicelinker.ConfigurationStore {
	if len(input) == 0 {
		return nil
	}
	v := input[0]

	appConfigurationId := v.AppConfigurationId
	return &servicelinker.ConfigurationStore{
		AppConfigurationId: pointer.To(appConfigurationId),
	}
}

func ExpandPublicNetworkSolution(input []PublicNetworkSolution) *servicelinker.PublicNetworkSolution {
	if len(input) == 0 {
		return nil
	}
	v := input[0]

	action := v.Action
	return &servicelinker.PublicNetworkSolution{
		Action: pointer.ToEnum[servicelinker.ActionType](action),
	}
}

func FlattenConfigurationInfo(input servicelinker.ConfigurationInfo) []ConfigurationInfo {
	var action string
	var configurationStore []ConfigurationStore

	if input.Action != nil {
		action = string(*input.Action)
	}

	if input.ConfigurationStore != nil {
		configurationStore = []ConfigurationStore{
			{
				AppConfigurationId: pointer.From(input.ConfigurationStore.AppConfigurationId),
			},
		}
	}

	return []ConfigurationInfo{
		{
			Action:             action,
			ConfigurationStore: configurationStore,
		},
	}
}

func FlattenPublicNetworkSolution(input servicelinker.PublicNetworkSolution) []PublicNetworkSolution {
	var action string

	if input.Action != nil {
		action = string(*input.Action)
	}

	return []PublicNetworkSolution{
		{
			Action: action,
		},
	}
}

func FlattenServiceConnectorAuthInfo(input servicelinker.AuthInfoBase, pwd string) []AuthInfoModel {
	var authType string
	var name string
	var secret string
	var clientId string
	var principalId string
	var subscriptionId string
	var certificate string

	if value, ok := input.(servicelinker.SecretAuthInfo); ok {
		authType = string(servicelinker.AuthTypeSecret)
		if value.Name != nil {
			name = *value.Name
		}
		secret = pwd
	}

	if _, ok := input.(servicelinker.SystemAssignedIdentityAuthInfo); ok {
		authType = string(servicelinker.AuthTypeSystemAssignedIdentity)
	}

	if value, ok := input.(servicelinker.UserAssignedIdentityAuthInfo); ok {
		authType = string(servicelinker.AuthTypeUserAssignedIdentity)
		if value.ClientId != nil {
			clientId = *value.ClientId
		}
		if value.SubscriptionId != nil {
			subscriptionId = *value.SubscriptionId
		}
	}

	if value, ok := input.(servicelinker.ServicePrincipalSecretAuthInfo); ok {
		authType = string(servicelinker.AuthTypeServicePrincipalSecret)
		clientId = value.ClientId
		principalId = value.PrincipalId
		secret = pwd
	}

	if value, ok := input.(servicelinker.ServicePrincipalCertificateAuthInfo); ok {
		authType = string(servicelinker.AuthTypeServicePrincipalCertificate)
		certificate = value.Certificate
		clientId = value.ClientId
		principalId = value.PrincipalId
	}

	return []AuthInfoModel{
		{
			Type:           authType,
			Name:           name,
			Secret:         secret,
			ClientId:       clientId,
			PrincipalId:    principalId,
			SubscriptionId: subscriptionId,
			Certificate:    certificate,
		},
	}
}

// TODO: Only support Azure resource for now. Will include ConfluentBootstrapServer and ConfluentSchemaRegistry in the future.
func FlattenTargetService(input servicelinker.TargetServiceBase) string {
	var targetServiceId string

	if value, ok := input.(servicelinker.AzureResource); ok {
		if value.Id != nil {
			targetServiceId = *value.Id
			if parsedId, err := parse.StorageAccountDefaultBlobID(targetServiceId); err == nil {
				storageAccountId := commonids.NewStorageAccountID(parsedId.SubscriptionId, parsedId.ResourceGroup, parsedId.StorageAccountName)
				targetServiceId = storageAccountId.ID()
			}
		}
	}

	return targetServiceId
}

func FlattenSecretStore(input servicelinker.SecretStore) []SecretStoreModel {
	return []SecretStoreModel{
		{
			KeyVaultId: pointer.From(input.KeyVaultId),
		},
	}
}
