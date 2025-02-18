package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT03ListClusters() {
	resp, err := req.R().
		SetPathParam("projectId", s.cfgProjectID).
		SetBearerAuthToken(s.cfgJWTToken).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		Get(s.cfgHost + "/cks/api/v1/project/{projectId}/clusters")

	s.Nil(err)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, err := s.FlattenJSON(resp.Bytes())
	s.Nil(err)

	// check
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^clusters.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}

	for i := 0; i < s.RegexLength(`^clusters.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("clusters.%d.id", i),
			fmt.Sprintf("clusters.%d.clusterName", i),
			fmt.Sprintf("clusters.%d.description", i),
			fmt.Sprintf("clusters.%d.user.id", i),
			fmt.Sprintf("clusters.%d.user.name", i),
			fmt.Sprintf("clusters.%d.user.account", i),
			fmt.Sprintf("clusters.%d.k8sVersion", i),
			fmt.Sprintf("clusters.%d.projectId", i),
			fmt.Sprintf("clusters.%d.endpointPublicAccess", i),
			fmt.Sprintf("clusters.%d.networkName", i),
			fmt.Sprintf("clusters.%d.networkId", i),
			fmt.Sprintf("clusters.%d.subnetName", i),
			fmt.Sprintf("clusters.%d.subnetId", i),
			fmt.Sprintf("clusters.%d.externalNetworkName", i),
			fmt.Sprintf("clusters.%d.masterFlavorId", i),
			fmt.Sprintf("clusters.%d.workerFlavorId", i),
			fmt.Sprintf("clusters.%d.masterCount", i),
			fmt.Sprintf("clusters.%d.workerCount", i),
			fmt.Sprintf("clusters.%d.publicEndpoint", i),
			fmt.Sprintf("clusters.%d.privateEndpoint", i),
			fmt.Sprintf("clusters.%d.publicIpType", i),
			fmt.Sprintf("clusters.%d.clusterStatus", i),
			fmt.Sprintf("clusters.%d.statusReason", i),
			fmt.Sprintf("clusters.%d.healthStatus", i),
			fmt.Sprintf("clusters.%d.healthStatusReason", i),
			fmt.Sprintf("clusters.%d.isKubeconfigDownload", i),
			fmt.Sprintf("clusters.%d.apiServerLog", i),
			fmt.Sprintf("clusters.%d.kubernetesAuditLog", i),
			fmt.Sprintf("clusters.%d.controllerManagerLog", i),
			fmt.Sprintf("clusters.%d.kubeSchedulerLog", i),
			fmt.Sprintf("clusters.%d.reviewStatus", i),
			fmt.Sprintf("clusters.%d.namespace", i),
			fmt.Sprintf("clusters.%d.createdAt", i),
			fmt.Sprintf("clusters.%d.updatedAt", i),
		}
		regexSG := fmt.Sprintf("^clusters.%d.securityGroups.\\d*.id", i)
		for j := 0; j < s.RegexLength(regexSG, flatten); j++ {
			keys = append(keys, fmt.Sprintf("clusters.%d.securityGroups.%d.id", i, j))
			keys = append(keys, fmt.Sprintf("clusters.%d.securityGroups.%d.name", i, j))
		}

		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}
	}
	s.ComplementarySetMapWithSkipRegex(allKeys, flatten, []interface{}{})
}
