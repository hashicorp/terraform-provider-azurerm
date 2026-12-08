// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Azure/go-autorest/autorest"
	"github.com/Azure/go-autorest/autorest/azure"
	"github.com/hashicorp/go-azure-helpers/lang/response"
)

// This code is a workaround for this bug https://github.com/Azure/azure-sdk-for-go/issues/2824
func HandleAzureSdkForGoBug2824(id string) string {
	return strings.Replace(id, "/Subscriptions/", "/subscriptions/", 1)
}

func WasBadRequestWithNotExist(resp *http.Response, err error) bool {
	var e autorest.DetailedError
	ok := errors.As(err, &e)
	if !ok {
		return false
	}

	var r *azure.RequestError
	ok = errors.As(e.Original, &r)
	if !ok {
		return false
	}

	if r.ServiceError == nil || len(r.ServiceError.Details) == 0 {
		return false
	}

	sc, ok := r.ServiceError.Details[0]["code"]
	if !ok {
		return false
	}

	return response.WasBadRequest(resp) && sc == "SubscriptionIdNotRegisteredWithSrs"
}
