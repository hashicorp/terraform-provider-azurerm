// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// acctest-provider is the provider as the acceptance tests run it when they are built with the `externalprovider` tag: its own program, which
// Terraform starts, so that no test has to be built with the whole provider. It serves exactly what the released provider serves, and with
// `-schema` prints a summary of its schema, which the tests cannot otherwise ask a separate program for.
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5/tf5server"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/localprovider"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func main() {
	// remove date and time stamp from log output as the plugin SDK already adds its own
	log.SetFlags(log.Flags() &^ (log.Ldate | log.Ltime))

	schema := flag.Bool("schema", false, "print a summary of the provider's schema and exit")
	flag.Parse()

	ctx := context.Background()

	providerServer, _, err := framework.ProtoV5ProviderServerFactory(ctx)
	if err != nil {
		log.Fatalf("creating AzureRM Provider Server: %+v", err)
	}

	if *schema {
		response, err := providerServer().GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
		if err != nil {
			log.Fatalf("reading the provider's schema: %+v", err)
		}

		if err := localprovider.WriteSchema(os.Stdout, response); err != nil {
			log.Fatalf("writing the provider's schema: %+v", err)
		}

		return
	}

	if err := tf5server.Serve("registry.terraform.io/hashicorp/azurerm", providerServer); err != nil {
		log.Fatal(err)
	}
}
