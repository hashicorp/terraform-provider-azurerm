// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_certificate

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/framework/typehelpers"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/data-plane/keyvault/7-4/certificates"
	"github.com/hashicorp/go-azure-sdk/data-plane/keyvault/7-4/secrets"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"golang.org/x/crypto/pkcs12"
)

var _ sdk.EphemeralResource = &KeyVaultCertificateEphemeralResource{}

func NewKeyVaultCertificateEphemeralResource() ephemeral.EphemeralResource {
	return &KeyVaultCertificateEphemeralResource{}
}

type KeyVaultCertificateEphemeralResource struct {
	sdk.EphemeralResourceMetadata
}

type KeyVaultCertificateEphemeralResourceModel struct {
	Name             types.String `tfsdk:"name"`
	KeyVaultID       types.String `tfsdk:"key_vault_id"`
	Version          types.String `tfsdk:"version"`
	Hex              types.String `tfsdk:"hex"`
	Pem              types.String `tfsdk:"pem"`
	Key              types.String `tfsdk:"key"`
	ExpirationDate   types.String `tfsdk:"expiration_date"`
	NotBeforeDate    types.String `tfsdk:"not_before_date"`
	CertificateCount types.Int64  `tfsdk:"certificate_count"`
}

func (e *KeyVaultCertificateEphemeralResource) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = "azurerm_key_vault_certificate"
}

func (e *KeyVaultCertificateEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	e.Defaults(req, resp)
}

func (e *KeyVaultCertificateEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: validation.StringIsNotEmpty,
					},
				},
			},

			"key_vault_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: commonids.ValidateKeyVaultID,
					},
				},
			},

			"version": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					typehelpers.WrappedStringValidator{
						Func: validation.StringIsNotEmpty,
					},
				},
			},

			"hex": schema.StringAttribute{
				Computed: true,
			},

			"pem": schema.StringAttribute{
				Computed: true,
			},

			"key": schema.StringAttribute{
				Computed: true,
			},

			"expiration_date": schema.StringAttribute{
				Computed: true,
			},

			"not_before_date": schema.StringAttribute{
				Computed: true,
			},

			"certificate_count": schema.Int64Attribute{
				Computed: true,
			},
		},
	}
}

func (e *KeyVaultCertificateEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	keyVaultsClient := keyvaultclient.From(e.Client)
	ctx, cancel := context.WithTimeout(ctx, time.Minute*5)
	defer cancel()

	var data KeyVaultCertificateEphemeralResourceModel

	if ok := e.DecodeOpen(ctx, req, resp, &data); !ok {
		return
	}

	keyVaultID, err := commonids.ParseKeyVaultID(data.KeyVaultID.ValueString())
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "", err)
		return
	}

	keyVaultBaseUri, err := keyVaultsClient.BaseUriForKeyVault(ctx, *keyVaultID)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("looking up base uri for certificate %q in %s", data.Name.ValueString(), keyVaultID), err)
		return
	}

	certificatesClient := keyVaultsClient.DataPlaneKeyVaultClient.Certificates.Clone(*keyVaultBaseUri)
	certResp, err := certificatesClient.GetCertificate(ctx, certificates.NewCertificateversionID(*keyVaultBaseUri, data.Name.ValueString(), data.Version.ValueString()))
	if err != nil {
		if response.WasNotFound(certResp.HttpResponse) {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("certificate %q does not exist in %s", data.Name.ValueString(), keyVaultID), err)
			return
		}
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("retrieving certificate %q from %s", data.Name.ValueString(), keyVaultID), err)
		return
	}

	cert := certResp.Model
	if cert == nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("retrieving certificate %q from %s", data.Name.ValueString(), keyVaultID), "model was nil")
		return
	}

	id, err := keyvault.ParseNestedItemID(pointer.From(cert.Id), keyvault.VersionTypeVersioned, keyvault.NestedItemTypeCertificate)
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, "", err)
		return
	}
	data.Version = types.StringValue(id.Version)

	if attributes := cert.Attributes; attributes != nil {
		if expires := attributes.Exp; expires != nil {
			data.ExpirationDate = types.StringValue(time.Unix(*expires, 0).UTC().Format(time.RFC3339))
		}

		if notBefore := attributes.Nbf; notBefore != nil {
			data.NotBeforeDate = types.StringValue(time.Unix(*notBefore, 0).UTC().Format(time.RFC3339))
		}
	}

	certificateData := ""
	if cert.Cer != nil {
		certBytes, err := base64.StdEncoding.DecodeString(*cert.Cer)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("decoding certificate data %q", id.Name), err)
			return
		}
		certificateData = strings.ToUpper(hex.EncodeToString(certBytes))
	}

	data.Hex = types.StringValue(certificateData)

	secretsClient := keyVaultsClient.DataPlaneKeyVaultClient.Secrets.Clone(id.KeyVaultBaseURL)
	secretResp, err := secretsClient.GetSecret(ctx, secrets.NewSecretversionID(id.KeyVaultBaseURL, id.Name, id.Version))
	if err != nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("retrieving certificate %q from %s", data.Name.ValueString(), keyVaultID), err)
		return
	}

	pfx := secretResp.Model
	if pfx == nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("retrieving certificate %q from %s", data.Name.ValueString(), keyVaultID), "secret model was nil")
		return
	}

	pemBlocks := make([]*pem.Block, 0)

	if *pfx.ContentType == "application/x-pkcs12" {
		bytes, err := base64.StdEncoding.DecodeString(*pfx.Value)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("decoding base64 certificate %q", id.Name), err)
			return
		}

		blocks, err := pkcs12.ToPEM(bytes, "")
		if err != nil {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("decoding certificate %q", id.Name), err)
			return
		}
		pemBlocks = blocks
	} else {
		block, rest := pem.Decode([]byte(*pfx.Value))
		if block == nil {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("decoding %q", id.Name), "no PEM block was found")
			return
		}
		pemBlocks = append(pemBlocks, block)
		for len(rest) > 0 {
			block, rest = pem.Decode(rest)
			pemBlocks = append(pemBlocks, block)
		}
	}

	var pemKey []byte
	var pemCerts [][]byte

	for _, block := range pemBlocks {
		if strings.Contains(block.Type, "PRIVATE KEY") {
			pemKey = block.Bytes
		}

		if strings.Contains(block.Type, "CERTIFICATE") {
			pemCerts = append(pemCerts, block.Bytes)
		}
	}

	var privateKey any

	if *pfx.ContentType == "application/x-pkcs12" {
		rsakey, err := x509.ParsePKCS1PrivateKey(pemKey)
		if err != nil {
			eckey, err := x509.ParseECPrivateKey(pemKey)
			if err != nil {
				sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("decoding private key %q not RSA or ECDSA type", id.Name), err)
				return
			}
			privateKey = eckey
		} else {
			privateKey = rsakey
		}
	} else {
		pkey, err := x509.ParsePKCS8PrivateKey(pemKey)
		if err != nil {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("decoding PKCS8 RSA private key %q", id.Name), err)
			return
		}
		privateKey = pkey
	}

	var keyX509 []byte
	var pemKeyHeader string
	if privateKey != nil {
		switch v := privateKey.(type) {
		case *ecdsa.PrivateKey:
			keyX509, err = x509.MarshalECPrivateKey(privateKey.(*ecdsa.PrivateKey))
			if err != nil {
				sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("marshalling private key %q of type %+v", id.Name, v), err)
				return
			}
			pemKeyHeader = "EC PRIVATE KEY"
		case *rsa.PrivateKey:
			keyX509 = x509.MarshalPKCS1PrivateKey(privateKey.(*rsa.PrivateKey))
			pemKeyHeader = "RSA PRIVATE KEY"
		default:
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("marshalling private key %q: key type %+v is not supported", id.Name, v), "only EC and RSA keys are supported")
			return
		}
	}

	keyBlock := &pem.Block{
		Type:  pemKeyHeader,
		Bytes: keyX509,
	}

	var keyPEM bytes.Buffer
	if err = pem.Encode(&keyPEM, keyBlock); err != nil {
		sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("encoding key for %q", id.Name), err)
		return
	}

	var certs strings.Builder

	for _, pemCert := range pemCerts {
		certBlock := &pem.Block{
			Type:  "CERTIFICATE",
			Bytes: pemCert,
		}

		var certPEM bytes.Buffer
		if err = pem.Encode(&certPEM, certBlock); err != nil {
			sdk.SetResponseErrorDiagnostic(resp, fmt.Sprintf("encoding PEM for %q", id.Name), err)
			return
		}
		certs.WriteString(certPEM.String())
	}

	data.Pem = types.StringValue(certs.String())
	data.Key = types.StringValue(keyPEM.String())
	data.CertificateCount = types.Int64Value(int64(len(pemCerts)))

	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
