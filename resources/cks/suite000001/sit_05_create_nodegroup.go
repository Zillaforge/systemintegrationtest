package suite000001

import (
	"net/http"
	cnt "systemintegrationtest/constants"

	"github.com/imroc/req/v3"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func (s *Suite000001) SIT05CreateNodegroup() {
	resp, err := req.R().
		SetPathParam("projectId", s.cfgProjectID).
		SetBearerAuthToken(s.cfgJWTToken).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		SetBodyJsonMarshal(struct {
			NodegroupName      string `json:"nodegroupName"`
			ClusterID          string `json:"clusterId"`
			WorkerFlavorID     string `json:"workerFlavorId"`
			HasGPU             bool   `json:"hasGpu"`
			WorkerCount        uint32 `json:"workerCount"`
			ExternalVolumeSize int64  `json:"externalVolumeSize"`
		}{
			NodegroupName:      s.sitNodegroupName,
			ClusterID:          s.sitClusterID,
			WorkerFlavorID:     mviper.GetString("resource.cks.openstack.worker_flavor_id"),
			WorkerCount:        1,
			ExternalVolumeSize: 100,
		}).Post(s.cfgHost + "/cks/api/v1/project/{projectId}/nodegroup")

	s.Nil(err)
	s.Equal(http.StatusCreated, resp.StatusCode)
	flatten, err := s.FlattenJSON(resp.Bytes())
	s.Nil(err)

	// check
	if s.HasKey(flatten, "id") {
		s.sitNodegroupID = flatten["id"].(string)
	}
	s.HasKey(flatten, "clusterId")
	s.Equal(s.sitClusterID, flatten["clusterId"])
	s.HasKey(flatten, "name")
	s.HasKey(flatten, "isDefaultNodegroup")
	s.HasKey(flatten, "flavorId")
	s.HasKey(flatten, "hasGPU")
	s.HasKey(flatten, "nodeCount")
	s.HasKey(flatten, "status")
	s.Equal(cnt.CksCreating, flatten["status"])
	s.HasKey(flatten, "rootVolumeSize")
	s.HasKey(flatten, "externalVolumeSize")
	s.HasKey(flatten, "reviewStatus")
	s.HasKey(flatten, "createdAt")
	s.Regexp(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`, flatten["createdAt"])
	s.HasKey(flatten, "updatedAt")
	s.Regexp(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`, flatten["updatedAt"])
}
