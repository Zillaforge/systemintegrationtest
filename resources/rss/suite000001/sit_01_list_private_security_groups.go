package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01ListPrivateSecurityGroups() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetQueryParams(
		map[string]string{
			"limit":  "-1",
			"offset": "0",
		},
	).Get(s.cfgHost + fmt.Sprintf("/rss/api/v1/project/%s/private_security_groups", s.cfgProjID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^securityGroups.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`^securityGroups.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("securityGroups.%d.id", i),
			fmt.Sprintf("securityGroups.%d.name", i),
			fmt.Sprintf("securityGroups.%d.description", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}

	}
	s.ComplementarySetMap(allKeys, flatten)

}
