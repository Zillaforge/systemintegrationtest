package suite000001

import (
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT12DownloadKubeconfig() {
	resp, err := req.R().
		SetPathParam("projectId", s.cfgProjectID).
		SetPathParam("clusterID", s.sitClusterID).
		SetBearerAuthToken(s.cfgJWTToken).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		Get(s.cfgHost + "/cks/api/v1/project/{projectId}/cluster/{clusterID}/download")

	s.Nil(err)
	s.Equal(http.StatusOK, resp.StatusCode)

	// check
	resp, err = req.R().
		SetPathParam("projectId", s.cfgProjectID).
		SetPathParam("clusterID", s.sitClusterID).
		SetBearerAuthToken(s.cfgJWTToken).
		SetHeader("x-availability-district", s.cfgXAvailabilityDistrict).
		Get(s.cfgHost + "/cks/api/v1/project/{projectId}/cluster/{clusterID}")

	s.Nil(err)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, err := s.FlattenJSON(resp.Bytes())
	s.Nil(err)
	s.HasKey(flatten, "isKubeconfigDownload")
	s.Equal(true, flatten["isKubeconfigDownload"])
}
