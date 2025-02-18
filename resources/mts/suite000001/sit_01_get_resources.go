package suite000001

import (
	"net/http"
	"regexp"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01GetResources() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetQueryParams(
		map[string]string{
			"token": s.cfgJWTToken,
		},
	).Get(s.cfgHost + "/mts/api/v1/admin/report/resources")
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	re := regexp.MustCompile(`(\w+)-(\w+)`)
	s.mtsResource = re.FindString(resp.String())
	if s.mtsResource == "" {
		panic("Can't find resource in response body.")
	}
}
