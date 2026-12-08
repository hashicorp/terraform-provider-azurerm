// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/custompollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

const (
	ZipDeployError    = 3
	ZipDeployComplete = 4
)

func GetCredentialsAndPublish(ctx context.Context, client *webapps.WebAppsClient, appID commonids.AppServiceId, sourceFile string) error {
	site, err := client.Get(ctx, appID)
	if err != nil {
		return fmt.Errorf("reading site %s to perform zip deploy: %+v", appID.SiteName, err)
	}

	if site.Model == nil {
		return fmt.Errorf("reading site %s to perform zip deploy: `model` was nil", appID.SiteName)
	}
	props := *site.Model.Properties
	if sslStates := props.HostNameSslStates; sslStates != nil {
		for _, v := range *sslStates {
			if v.Name != nil && *v.Name != "" && pointer.From(v.HostType) == webapps.HostTypeRepository {
				user, passwd, err := GetSitePublishingCredentials(ctx, client, appID)
				if err != nil {
					return err
				}
				httpsHost := "https://" + *v.Name

				if err := PublishZipDeployLocalFileKuduPush(ctx, httpsHost, *user, *passwd, client.Client.UserAgent, sourceFile); err != nil {
					return fmt.Errorf("publishing source (%s) to site %s: %+v", sourceFile, appID, err)
				}

				continue
			}
		}
	} else {
		return fmt.Errorf("could not determine SCM Site name for Site %s for Zip Deployment", appID)
	}

	return nil
}

func GetCredentialsAndPublishSlot(ctx context.Context, client *webapps.WebAppsClient, id webapps.SlotId, sourceFile string) error {
	site, err := client.GetSlot(ctx, id)
	if err != nil {
		return fmt.Errorf("reading site %s to perform zip deploy: %+v", id.SiteName, err)
	}

	if site.Model == nil || site.Model.Properties == nil {
		return fmt.Errorf("reading site %s to perform zip deploy: `model` or `properties` was nil", id.SiteName)
	}
	props := *site.Model.Properties
	if sslStates := props.HostNameSslStates; sslStates != nil {
		for _, v := range *sslStates {
			if v.Name != nil && *v.Name != "" && pointer.From(v.HostType) == webapps.HostTypeRepository {
				user, passwd, err := GetSitePublishingCredentialsSlot(ctx, client, id)
				if err != nil {
					return err
				}
				httpsHost := "https://" + *v.Name

				if err := PublishZipDeployLocalFileKuduPush(ctx, httpsHost, *user, *passwd, client.Client.UserAgent, sourceFile); err != nil {
					return fmt.Errorf("publishing source (%s) to site %s: %+v", sourceFile, id, err)
				}

				continue
			}
		}
	} else {
		return fmt.Errorf("could not determine SCM Site name for Slot %s for Zip Deployment", id)
	}

	return nil
}

func GetSitePublishingCredentials(ctx context.Context, client *webapps.WebAppsClient, appID commonids.AppServiceId) (user *string, passwd *string, err error) {
	siteCredentials, err := ListPublishingCredentials(ctx, client, appID)
	if err != nil {
		return nil, nil, err
	}

	if siteCredentials.Properties != nil {
		return pointer.To(siteCredentials.Properties.PublishingUserName), siteCredentials.Properties.PublishingPassword, nil
	}
	return nil, nil, fmt.Errorf("could not decode Publishing Credential information for %s", appID)
}

func GetSitePublishingCredentialsSlot(ctx context.Context, client *webapps.WebAppsClient, id webapps.SlotId) (user *string, passwd *string, err error) {
	siteCredentials, err := ListPublishingCredentialsSlot(ctx, client, id)
	if err != nil {
		return nil, nil, err
	}

	if siteCredentials.Properties != nil {
		return pointer.To(siteCredentials.Properties.PublishingUserName), siteCredentials.Properties.PublishingPassword, nil
	}
	return nil, nil, fmt.Errorf("could not decode Publishing Credential information for %s", id)
}

func PublishZipDeployLocalFileKuduPush(ctx context.Context, host string, user string, passwd string, userAgent string, zipSource string) error {
	f, err := os.Open(zipSource)
	if err != nil {
		return err
	}

	publishEndpoint := host + "/api/zipdeploy?isAsync=true"
	statusEndpoint := host + "/api/deployments/latest"

	// The deployment service can be unavailable if the app is recycling. This could take a while to come back up and timeout so instead we
	// poll the deployment service status endpoint until it is available.
	if err := PollDeploymentServiceStatus(ctx, host, user, passwd); err != nil {
		return fmt.Errorf("checking deployment service status: %+v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, publishEndpoint, f)
	if err != nil {
		return fmt.Errorf("preparing publish request: %+v", err)
	}

	req.SetBasicAuth(user, passwd)
	req.Header["Cache-Control"] = []string{"no-cache"}
	req.Header["User-Agent"] = []string{userAgent}
	req.Header["Content-Type"] = []string{"application/octet-stream"}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending publish request: %+v", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		if resp.StatusCode == http.StatusConflict {
			return fmt.Errorf("publishing Zip Deployment failed with %s - Another operation is in progress or your application is not configured for Zip deployments", resp.Status)
		}
		return fmt.Errorf("publishing failed with status code %s", resp.Status)
	}

	statusReq, err := http.NewRequestWithContext(ctx, http.MethodGet, statusEndpoint, http.NoBody)
	if err != nil {
		return err
	}

	statusReq.SetBasicAuth(user, passwd)
	deadline, ok := ctx.Deadline()
	if !ok {
		return errors.New("publish request context had no deadline")
	}

	deployWait := &pluginsdk.StateChangeConf{
		Pending:      []string{"pending"},
		Target:       []string{"complete"},
		PollInterval: 10 * time.Second,
		Delay:        10 * time.Second,
		Timeout:      time.Until(deadline),
		Refresh:      CheckZipDeploymentStatusRefresh(statusReq),
	}

	if _, err := deployWait.WaitForStateContext(ctx); err != nil {
		return errors.New("waiting for Zip Deployment to complete")
	}

	return nil
}

func CheckZipDeploymentStatusRefresh(r *http.Request) pluginsdk.StateRefreshFunc {
	return func() (any, string, error) {
		resp, err := http.DefaultClient.Do(r) //nolint:gosec // the request is built by the provider for the app's own deployment endpoint
		if err != nil {
			return nil, "", err
		}

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
			return nil, "", fmt.Errorf("reading Zip Deployment status: %s", resp.Status)
		}
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, "", errors.New("reading status response body for Zip Deploy")
		}

		body := make(map[string]any)
		if err = json.Unmarshal(respBody, &body); err != nil {
			return nil, "", errors.New("could not parse status response for Zip Deploy")
		}

		if statusRaw, ok := body["status"]; ok && statusRaw != nil {
			if status, ok := statusRaw.(float64); ok {
				switch status {
				case ZipDeployError:
					return nil, "", errors.New("zip deployment failed")
				case ZipDeployComplete:
					return status, "complete", nil
				default:
					return status, "pending", nil
				}
			}
		}

		return nil, "", errors.New("could not determine status from deployment response")
	}
}

func PollDeploymentServiceStatus(ctx context.Context, host string, user string, passwd string) error {
	warmupEndpoint := host + "/deployments?warmup=true"

	statusReq, err := http.NewRequestWithContext(ctx, http.MethodGet, warmupEndpoint, http.NoBody)
	if err != nil {
		return err
	}

	statusReq.SetBasicAuth(user, passwd)

	pollerType := custompollers.NewAppServiceDeploymentServicePoller(statusReq)
	poller := pollers.NewPoller(pollerType, 10*time.Second, pollers.DefaultNumberOfDroppedConnectionsToAllow)

	if err = poller.PollUntilDone(ctx); err != nil {
		return fmt.Errorf("waiting for deployment service to be ready: %+v", err)
	}

	return nil
}
