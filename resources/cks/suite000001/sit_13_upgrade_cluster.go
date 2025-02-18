package suite000001

import (
	"net/http"
	cnt "systemintegrationtest/constants"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT13UpgradeCluster() {
	resp, err := req.R().
		SetPathParam("projectId", s.cfgProjectID).
		SetPathParam("clusterID", s.sitClusterID).
		SetBearerAuthToken(s.cfgJWTToken).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		SetBodyJsonMarshal(struct {
			K8sVersion string `json:"k8sVersion"`
		}{
			K8sVersion: s.upgradeK8sVersion,
		}).Post(s.cfgHost + "/cks/api/v1/project/{projectId}/cluster/{clusterID}/upgrade")

	s.Nil(err)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, err := s.FlattenJSON(resp.Bytes())
	s.Nil(err)

	// check
	s.HasKey(flatten, "id")
	s.HasKey(flatten, "clusterName")
	s.HasKey(flatten, "description")
	s.HasKey(flatten, "user.id")
	s.HasKey(flatten, "user.name")
	s.HasKey(flatten, "user.account")
	s.HasKey(flatten, "k8sVersion")
	s.HasKey(flatten, "projectId")
	s.HasKey(flatten, "endpointPublicAccess")
	s.HasKey(flatten, "networkName")
	s.HasKey(flatten, "networkId")
	s.HasKey(flatten, "subnetName")
	s.HasKey(flatten, "subnetId")
	s.HasKey(flatten, "externalNetworkName")
	s.HasKey(flatten, "securityGroups.0.id")
	s.HasKey(flatten, "securityGroups.0.name")
	s.HasKey(flatten, "masterFlavorId")
	s.HasKey(flatten, "workerFlavorId")
	s.HasKey(flatten, "masterCount")
	s.HasKey(flatten, "workerCount")
	s.HasKey(flatten, "publicEndpoint")
	s.HasKey(flatten, "privateEndpoint")
	s.HasKey(flatten, "publicIpType")
	s.HasKey(flatten, "clusterStatus")
	s.Equal(cnt.CksUpdating, flatten["clusterStatus"])
	s.HasKey(flatten, "statusReason")
	s.HasKey(flatten, "healthStatus")
	s.HasKey(flatten, "healthStatusReason")
	s.HasKey(flatten, "isKubeconfigDownload")
	s.HasKey(flatten, "apiServerLog")
	s.HasKey(flatten, "kubernetesAuditLog")
	s.HasKey(flatten, "controllerManagerLog")
	s.HasKey(flatten, "kubeSchedulerLog")
	s.HasKey(flatten, "kubeSchedulerLog")
	s.HasKey(flatten, "reviewStatus")
	s.HasKey(flatten, "namespace")
	s.Regexp(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`, flatten["createdAt"])
	s.HasKey(flatten, "updatedAt")
	s.Regexp(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`, flatten["updatedAt"])
}
