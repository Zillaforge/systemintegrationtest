package suite000001

import (
	"fmt"
	"net/http"
	cnt "systemintegrationtest/constants"
	"time"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT04CheckCreateCluster() {
	// // 建立一個每分鐘執行一次的 ticker
	// ticker := time.Tick(time.Minute)

	// 建立一個每分鐘執行一次的 ticker
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	// 迴圈列印目前執行了幾分鐘
	for i := 1; i <= cnt.CreateActionWaitTimeInMinutes; i++ {
		// 列印目前執行第幾分鐘
		fmt.Printf("=== SIT04CheckCreateCluster executed for %d minutes ===\n", i)

		// 等待 ticker 觸發
		<-ticker.C

		// Get Cluster
		resp, err := req.R().
			SetPathParam("projectId", s.cfgProjectID).
			SetPathParam("clusterID", s.sitClusterID).
			SetBearerAuthToken(s.cfgJWTToken).
			SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
			Get(s.cfgHost + "/cks/api/v1/project/{projectId}/cluster/{clusterID}")
		s.Nil(err)
		s.Equal(http.StatusOK, resp.StatusCode)
		flatten, err := s.FlattenJSON(resp.Bytes())
		s.Nil(err)

		// check
		if flatten["clusterStatus"] == cnt.CksReady {
			fmt.Printf("=== Cluster %s create completed ===\n", s.sitClusterID)
			break
		} else if flatten["clusterStatus"] == cnt.CksCreating {
			continue
		} else {
			// get unexpected clusterStatus
			s.Fail(fmt.Sprintf("cluster status got: %#v, cluster reason: %#v", flatten["clusterStatus"], flatten["statusReason"]))
			break
		}
	}
}
