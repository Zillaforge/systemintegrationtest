package suite000001

import (
	"net/http"
	cnt "systemintegrationtest/constants"

	"github.com/imroc/req/v3"
	"github.com/Zillaforge/toolkits/mviper"
)

func (s *Suite000001) SIT01CreateCluster() {
	resp, err := req.R().
		SetBearerAuthToken(s.cfgJWTToken).
		SetPathParam("projectId", s.cfgProjectID).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		SetBodyJsonMarshal(struct {
			ClusterName          string   `json:"clusterName"`
			Description          string   `json:"description"`
			K8sVersion           string   `json:"k8sVersion"`
			EndpointPublicAccess bool     `json:"endpointPublicAccess"`
			StaticIP             string   `json:"staticIp"`
			SecurityGroupIDs     []string `json:"securityGroupIds"`
			WorkerFlavorID       string   `json:"workerFlavorId"`
			HasGPU               bool     `json:"hasGpu"`
			MasterCount          uint32   `json:"masterCount"`
			WorkerCount          uint32   `json:"workerCount"`
			ApiServerLog         bool     `json:"apiServerLog"`
			KubernetesAuditLog   bool     `json:"kubernetesAuditLog"`
			ControllerManagerLog bool     `json:"controllerManagerLog"`
			KubeSchedulerLog     bool     `json:"kubeSchedulerLog"`
		}{
			ClusterName:          s.sitClusterName,
			Description:          s.sitDescription,
			K8sVersion:           s.k8sVersion,
			EndpointPublicAccess: true,
			StaticIP:             "",
			SecurityGroupIDs:     mviper.GetStringSlice("resource.cks.openstack.security_group_ids"),
			WorkerFlavorID:       mviper.GetString("resource.cks.openstack.worker_flavor_id"),
			HasGPU:               false,
			MasterCount:          1,
			WorkerCount:          1,
			ApiServerLog:         true,
			KubernetesAuditLog:   true,
			ControllerManagerLog: true,
			KubeSchedulerLog:     true,
		}).Post(s.cfgHost + "/cks/api/v1/project/{projectId}/cluster")

	s.Nil(err)
	s.Equal(http.StatusCreated, resp.StatusCode)
	flatten, err := s.FlattenJSON(resp.Bytes())
	s.Nil(err)

	// check
	if s.HasKey(flatten, "id") {
		s.sitClusterID = flatten["id"].(string)
	}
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
	s.Equal(cnt.CksCreating, flatten["clusterStatus"])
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
