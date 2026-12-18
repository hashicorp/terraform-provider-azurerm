// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"context"
	"flag"
	"log"
	"os"
	"runtime/debug"
	"strconv"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5/tf5server"
	"github.com/hashicorp/terraform-provider-azurerm/internal/provider/framework"
)

func main() {
	var debugMode bool

	// remove date and time stamp from log output as the plugin SDK already adds its own
	log.SetFlags(log.Flags() &^ (log.Ldate | log.Ltime))

	flag.BoolVar(&debugMode, "debuggable", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	// ARM_GOGC sets how often memory is cleaned up, as GOGC does, but for this provider only: lower uses less memory and more CPU. It is read before
	// anything else so it also covers start-up, when the provider uses the most memory.
	if v := os.Getenv("ARM_GOGC"); v != "" {
		percent, err := strconv.Atoi(v)
		if err != nil {
			log.Printf("[WARN] ignoring `ARM_GOGC`, which must be a whole number: %+v", err)
		} else {
			debug.SetGCPercent(percent)
		}
	}

	providerServer, _, err := framework.ProtoV5ProviderServerFactory(context.Background())
	if err != nil {
		log.Fatalf("creating AzureRM Provider Server: %+v", err)
	}

	var serveOpts []tf5server.ServeOpt

	if debugMode {
		serveOpts = append(serveOpts, tf5server.WithManagedDebug())
	}

	if err = tf5server.Serve("registry.terraform.io/hashicorp/azurerm", providerServer, serveOpts...); err != nil {
		log.Fatal(err)
	}
}
