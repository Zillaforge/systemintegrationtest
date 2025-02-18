package suite000001

import (
	"net/http"
	"time"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT02ReportQuery() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetBody(
		map[string]interface{}{
			"projectId": s.cfgProjID,
			"month":     time.Now().Format("200601"),
			"resource":  s.mtsResource,
		},
	).Post(s.cfgHost + "/mts/api/v1/admin/report/query")
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
}
