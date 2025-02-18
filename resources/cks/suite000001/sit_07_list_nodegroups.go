package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT07ListNodegroups() {
	resp, err := req.R().
		SetPathParam("projectId", s.cfgProjectID).
		SetQueryParam("clusterId", s.sitClusterID).
		SetBearerAuthToken(s.cfgJWTToken).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		Get(s.cfgHost + "/cks/api/v1/project/{projectId}/nodegroups")

	s.Nil(err)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, err := s.FlattenJSON(resp.Bytes())
	s.Nil(err)

	// check
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^nodegroups.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}

	for i := 0; i < s.RegexLength(`^nodegroups.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("nodegroups.%d.id", i),
			fmt.Sprintf("nodegroups.%d.clusterId", i),
			fmt.Sprintf("nodegroups.%d.name", i),
			fmt.Sprintf("nodegroups.%d.isDefaultNodegroup", i),
			fmt.Sprintf("nodegroups.%d.flavorId", i),
			fmt.Sprintf("nodegroups.%d.hasGPU", i),
			fmt.Sprintf("nodegroups.%d.nodeCount", i),
			fmt.Sprintf("nodegroups.%d.status", i),
			fmt.Sprintf("nodegroups.%d.rootVolumeSize", i),
			fmt.Sprintf("nodegroups.%d.externalVolumeSize", i),
			fmt.Sprintf("nodegroups.%d.reviewStatus", i),
			fmt.Sprintf("nodegroups.%d.createdAt", i),
			fmt.Sprintf("nodegroups.%d.updatedAt", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}
	}
	s.ComplementarySetMapWithSkipRegex(allKeys, flatten, []interface{}{})
}
