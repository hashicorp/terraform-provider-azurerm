// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_certificate_data

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
	"golang.org/x/crypto/pkcs12"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access data stored in an existing Key Vault Certificate.",
		Read:        dataSourceArmKeyVaultCertificateDataRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Key Vault Secret.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: keyvault.ValidateNestedItemName,
				},

				"key_vault_id": commonschema.ResourceIDReferenceRequired(&commonids.KeyVaultId{}, "Key Vault"),

				"version": {
					Description: "The version of the certificate to look up.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// Note: O+C because Azure returns a version in the ID, which is set into state
					Computed: true,
				},

				// Computed

				"hex": {
					Description: "The raw Key Vault Certificate data represented as a hexadecimal string.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"pem": {
					Description: "The Key Vault Certificate in PEM format.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"key": {
					Description: "The Key Vault Certificate Key.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"expires": {
					Description: "Expiry date of certificate in RFC3339 format.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"not_before": {
					Description: "Not Before date of certificate in RFC3339 format.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"certificates_count": {
					Description: "Amount of certificates in the chain in case Key Vault Certificate is a bundle (e.g. has an intermediate certificate).",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceArmKeyVaultCertificateDataRead(d *pluginsdk.ResourceData, meta any) error {
	keyVaultsClient := keyvaultclient.From(meta)
	client := keyvaultclient.From(meta).ManagementClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	keyVaultId, err := commonids.ParseKeyVaultID(d.Get("key_vault_id").(string))
	if err != nil {
		return err
	}
	version := d.Get("version").(string)

	keyVaultBaseUri, err := keyVaultsClient.BaseUriForKeyVault(ctx, *keyVaultId)
	if err != nil {
		return fmt.Errorf("looking up Key %q vault url from id %q: %+v", name, keyVaultId, err)
	}

	cert, err := client.GetCertificate(ctx, *keyVaultBaseUri, name, version)
	if err != nil {
		if response.WasNotFound(cert.Response.Response) {
			return fmt.Errorf("the Certificate %q was not found in Key Vault at URI %q", name, *keyVaultBaseUri)
		}

		return fmt.Errorf("reading Key Vault Certificate: %+v", err)
	}

	if cert.ID == nil || *cert.ID == "" {
		return fmt.Errorf("failure reading Key Vault Certificate ID for %q", name)
	}

	id, err := keyvault.ParseNestedItemID(*cert.ID, keyvault.VersionTypeVersioned, keyvault.NestedItemTypeCertificate)
	if err != nil {
		return err
	}
	d.SetId(id.ID())

	d.Set("name", id.Name)

	d.Set("version", id.Version)

	certificateData := ""
	if contents := cert.Cer; contents != nil {
		certificateData = strings.ToUpper(hex.EncodeToString(*contents))
	}
	d.Set("hex", certificateData)

	expireString, err := cert.Attributes.Expires.MarshalText()
	if err != nil {
		return fmt.Errorf("parsing expiry time of certificate: %+v", err)
	}

	e, err := time.Parse(time.RFC3339, string(expireString))
	if err != nil {
		return fmt.Errorf("converting text to Time struct: %+v", err)
	}

	d.Set("expires", e.Format(time.RFC3339))

	notBeforeString, err := cert.Attributes.NotBefore.MarshalText()
	if err != nil {
		return fmt.Errorf("parsing not-before time of certificate: %+v", err)
	}

	n, err := time.Parse(time.RFC3339, string(notBeforeString))
	if err != nil {
		return fmt.Errorf("converting text to Time struct: %+v", err)
	}

	d.Set("not_before", n.Format(time.RFC3339))

	// Get PFX
	pfx, err := client.GetSecret(ctx, id.KeyVaultBaseURL, id.Name, id.Version)
	if err != nil {
		return fmt.Errorf("retrieving certificate %q from keyvault: %+v", id.Name, err)
	}

	var PEMBlocks []*pem.Block

	if *pfx.ContentType == "application/x-pkcs12" {
		bytes, err := base64.StdEncoding.DecodeString(*pfx.Value)
		if err != nil {
			return fmt.Errorf("decoding base64 certificate (%q): %+v", id.Name, err)
		}

		// note PFX passwords are set to an empty string in Key Vault, this include password protected PFX uploads.
		blocks, err := pkcs12.ToPEM(bytes, "")
		if err != nil {
			return fmt.Errorf("decoding certificate (%q): %+v", id.Name, err)
		}
		PEMBlocks = blocks
	} else {
		block, rest := pem.Decode([]byte(*pfx.Value))
		if block == nil {
			return fmt.Errorf("decoding certificate (%q): no PEM block was found", id.Name)
		}
		PEMBlocks = append(PEMBlocks, block)
		for len(rest) > 0 {
			block, rest = pem.Decode(rest)
			PEMBlocks = append(PEMBlocks, block)
		}
	}

	var pemKey []byte
	var pemCerts [][]byte

	for _, block := range PEMBlocks {
		if strings.Contains(block.Type, "PRIVATE KEY") {
			pemKey = block.Bytes
		}

		if strings.Contains(block.Type, "CERTIFICATE") {
			log.Printf("[DEBUG] Adding Cerrtificate block")
			pemCerts = append(pemCerts, block.Bytes)
		}
	}

	var privateKey any

	if *pfx.ContentType == "application/x-pkcs12" {
		rsakey, err := x509.ParsePKCS1PrivateKey(pemKey)
		if err != nil {
			// try to parse as a EC key
			eckey, err := x509.ParseECPrivateKey(pemKey)
			if err != nil {
				return fmt.Errorf("decoding private key: not RSA or ECDSA type (%q): %+v", id.Name, err)
			}
			privateKey = eckey
		} else {
			privateKey = rsakey
		}
	} else {
		pkey, err := x509.ParsePKCS8PrivateKey(pemKey)
		if err != nil {
			return fmt.Errorf("decoding PKCS8 RSA private key (%q): %+v", id.Name, err)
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
				return fmt.Errorf("marshalling private key type %+v (%q): %+v", v, id.Name, err)
			}
			pemKeyHeader = "EC PRIVATE KEY"
		case *rsa.PrivateKey:
			keyX509 = x509.MarshalPKCS1PrivateKey(privateKey.(*rsa.PrivateKey))
			pemKeyHeader = "RSA PRIVATE KEY"
		default:
			return fmt.Errorf("marshalling private key type %+v (%q): key type is not supported", v, id.Name)
		}
	}

	// Encode Key and PEM
	keyBlock := &pem.Block{
		Type:  pemKeyHeader,
		Bytes: keyX509,
	}

	var keyPEM bytes.Buffer
	if err = pem.Encode(&keyPEM, keyBlock); err != nil {
		return fmt.Errorf("encoding Key Vault Certificate Key: %+v", err)
	}

	var certs strings.Builder

	for _, pemCert := range pemCerts {
		certBlock := &pem.Block{
			Type:  "CERTIFICATE",
			Bytes: pemCert,
		}

		var certPEM bytes.Buffer
		if err = pem.Encode(&certPEM, certBlock); err != nil {
			return fmt.Errorf("encoding Key Vault Certificate PEM: %+v", err)
		}
		certs.WriteString(certPEM.String())
	}

	d.Set("pem", certs.String())
	d.Set("key", keyPEM.String())
	d.Set("certificates_count", len(pemCerts))

	return tags.FlattenAndSet(d, cert.Tags)
}
