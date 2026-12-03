// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdb_cassandra_cluster

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cosmosdb/2026-03-15/openapis"
)

func expandCassandraClusterIdentity(input []any) (*identity.SystemAssigned, error) {
	expanded, err := identity.ExpandSystemAssigned(input)
	if err != nil {
		return nil, err
	}

	return &identity.SystemAssigned{
		Type: expanded.Type,
	}, nil
}

func expandCassandraClusterCertificate(input []any) *[]openapis.Certificate {
	results := make([]openapis.Certificate, 0)

	for _, pem := range input {
		result := openapis.Certificate{
			Pem: pointer.To(pem.(string)),
		}
		results = append(results, result)
	}

	return &results
}

func expandCassandraClusterExternalSeedNode(input []any) *[]openapis.SeedNode {
	results := make([]openapis.SeedNode, 0)

	for _, ipAddress := range input {
		result := openapis.SeedNode{
			IPAddress: pointer.To(ipAddress.(string)),
		}
		results = append(results, result)
	}

	return &results
}
