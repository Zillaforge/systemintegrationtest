package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01ListProjectIDLogs() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetQueryParams(
		map[string]string{
			"limit":  "-1",
			"offset": "0",
		},
	).Get(s.cfgHost + fmt.Sprintf("/ats/api/v1/project/%s/logs", s.cfgProjID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "total")

}
