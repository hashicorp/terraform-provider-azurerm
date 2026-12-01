// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package nginx_certificate

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/nginx/2024-11-01-preview/nginxcertificate"
	"github.com/hashicorp/go-azure-sdk/resource-manager/nginx/2024-11-01-preview/nginxdeployment"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	nginxclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/nginx/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type CertificateDataSourceModel struct {
	Name                       string `tfschema:"name"`
	NginxDeploymentId          string `tfschema:"nginx_deployment_id"`
	CertificateVirtualPath     string `tfschema:"certificate_virtual_path"`
	KeyVirtualPath             string `tfschema:"key_virtual_path"`
	KeyVaultSecretId           string `tfschema:"key_vault_secret_id"`
	SHA1Thumbprint             string `tfschema:"sha1_thumbprint"`
	KeyVaultSecretVersion      string `tfschema:"key_vault_secret_version"`
	KeyVaultSecretCreationDate string `tfschema:"key_vault_secret_creation_date"`
	ErrorCode                  string `tfschema:"error_code"`
	ErrorMessage               string `tfschema:"error_message"`
}

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (m DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the NGINX Certificate.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"nginx_deployment_id": {
			Description:  "The ID of the NGINX Deployment that the certificate is associated with.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: nginxdeployment.ValidateNginxDeploymentID,
		},
	}
}

func (m DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"key_virtual_path": {
			Description: "The path to the key file of the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"certificate_virtual_path": {
			Description: "The path to the certificate file of the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"key_vault_secret_id": {
			Description: "The ID of the Key Vault Secret for the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"sha1_thumbprint": {
			Description: "The SHA-1 thumbprint of the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"key_vault_secret_version": {
			Description: "The version of the certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"key_vault_secret_creation_date": {
			Description: "The date/time the certificate was created in Azure Key Vault.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"error_code": {
			Description: "The error code of the certificate error, if any.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"error_message": {
			Description: "The error message of the certificate error, if any.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (m DataSource) ModelObject() any {
	return &CertificateDataSourceModel{}
}

func (m DataSource) ResourceType() string {
	return "azurerm_nginx_certificate"
}

func (m DataSource) Description() string {
	return "Use this data source to access information about an existing NGINX Certificate."
}

func (m DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := nginxclient.From(metadata.Client).NginxCertificate
			var model CertificateDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return err
			}
			deploymentId, err := nginxdeployment.ParseNginxDeploymentID(model.NginxDeploymentId)
			if err != nil {
				return err
			}
			id := nginxcertificate.NewCertificateID(
				deploymentId.SubscriptionId,
				deploymentId.ResourceGroupName,
				deploymentId.NginxDeploymentName,
				model.Name,
			)
			result, err := client.CertificatesGet(ctx, id)
			if err != nil {
				if response.WasNotFound(result.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			output := CertificateDataSourceModel{
				Name:              id.CertificateName,
				NginxDeploymentId: deploymentId.ID(),
			}

			if model := result.Model; model != nil {
				prop := result.Model.Properties
				output.KeyVirtualPath = pointer.From(prop.KeyVirtualPath)
				output.KeyVaultSecretId = pointer.From(prop.KeyVaultSecretId)
				output.CertificateVirtualPath = pointer.From(prop.CertificateVirtualPath)
				output.SHA1Thumbprint = pointer.From(prop.Sha1Thumbprint)
				output.KeyVaultSecretVersion = pointer.From(prop.KeyVaultSecretVersion)
				output.KeyVaultSecretCreationDate = pointer.From(prop.KeyVaultSecretCreated)
				if prop.CertificateError != nil {
					output.ErrorCode = pointer.From(prop.CertificateError.Code)
					output.ErrorMessage = pointer.From(prop.CertificateError.Message)
				}
			}

			metadata.SetID(id)
			return metadata.Encode(&output)
		},
	}
}
