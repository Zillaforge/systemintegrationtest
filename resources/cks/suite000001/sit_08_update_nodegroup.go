package suite000001

import (
	"net/http"
	cnt "systemintegrationtest/constants"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT08UpdateNodegroup() {
	resp, err := req.R().
		SetPathParam("projectId", s.cfgProjectID).
		SetPathParam("nodegroupID", s.sitNodegroupID).
		SetBearerAuthToken(s.cfgJWTToken).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		SetBodyJsonMarshal(struct {
			NodeCount int32 `json:"nodeCount"`
		}{
			NodeCount: 2,
		}).Put(s.cfgHost + "/cks/api/v1/project/{projectId}/nodegroup/{nodegroupID}")

	s.Nil(err)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, err := s.FlattenJSON(resp.Bytes())
	s.Nil(err)

	// check
	s.HasKey(flatten, "id")
	s.HasKey(flatten, "clusterId")
	s.Equal(s.sitClusterID, flatten["clusterId"])
	s.HasKey(flatten, "name")
	s.HasKey(flatten, "isDefaultNodegroup")
	s.HasKey(flatten, "flavorId")
	s.HasKey(flatten, "hasGPU")
	s.HasKey(flatten, "nodeCount")
	s.HasKey(flatten, "status")
	s.Equal(cnt.CksUpdating, flatten["status"])
	s.HasKey(flatten, "rootVolumeSize")
	s.HasKey(flatten, "externalVolumeSize")
	s.HasKey(flatten, "reviewStatus")
	s.HasKey(flatten, "createdAt")
	s.Regexp(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`, flatten["createdAt"])
	s.HasKey(flatten, "updatedAt")
	s.Regexp(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z`, flatten["updatedAt"])
}
