package suite000001

import (
	"fmt"
	"net/http"
	cnt "systemintegrationtest/constants"
	"time"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT06CheckCreateNodegroup() {
	// 建立一個每分鐘執行一次的 ticker
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	// 迴圈列印目前執行了幾分鐘
	for i := 1; i <= cnt.CreateActionWaitTimeInMinutes; i++ {
		// 列印目前執行第幾分鐘
		fmt.Printf("=== SIT06CheckCreateNodegroup executed for %d minutes ===\n", i)

		// 等待 ticker 觸發
		<-ticker.C

		// Get Nodegroup
		resp, err := req.R().
			SetPathParam("projectId", s.cfgProjectID).
			SetPathParam("nodegroupID", s.sitNodegroupID).
			SetBearerAuthToken(s.cfgJWTToken).
			SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
			Get(s.cfgHost + "/cks/api/v1/project/{projectId}/nodegroup/{nodegroupID}")
		s.Nil(err)
		s.Equal(http.StatusOK, resp.StatusCode)
		flattenNodegroup, err := s.FlattenJSON(resp.Bytes())
		s.Nil(err)

		// check
		if flattenNodegroup["status"] == cnt.CksReady {
			fmt.Printf("=== Nodegroup %s create completed ===\n", s.sitNodegroupID)
			break
		} else if flattenNodegroup["status"] == cnt.CksCreating {
			continue
		} else {
			// get unexpected nodegroup status
			// Get Cluster
			resp, err := req.R().
				SetPathParam("projectId", s.cfgProjectID).
				SetPathParam("clusterID", s.sitClusterID).
				SetBearerAuthToken(s.cfgJWTToken).
				SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
				Get(s.cfgHost + "/cks/api/v1/project/{projectId}/cluster/{clusterID}")
			s.Nil(err)
			s.Equal(http.StatusOK, resp.StatusCode)
			flattenCluster, err := s.FlattenJSON(resp.Bytes())
			s.Nil(err)

			s.Fail(fmt.Sprintf("nodegroup status got: %#v, cluster reason: %#v",
				flattenNodegroup["status"],
				flattenCluster["statusReason"]),
			)
			break
		}
	}
}
