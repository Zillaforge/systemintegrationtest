package suite000002

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000002) SIT01ListPrivateNetworks() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetQueryParams(
		map[string]string{
			"limit":  "-1",
			"offset": "0",
		},
	).Get(s.cfgHost + fmt.Sprintf("/rss/api/v1/project/%s/private_networks", s.cfgProjID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^networks.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`^networks.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("networks.%d.id", i),
			fmt.Sprintf("networks.%d.name", i),
			fmt.Sprintf("networks.%d.description", i),
			fmt.Sprintf("networks.%d.cidr", i),
			fmt.Sprintf("networks.%d.gateway", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}

	}
	s.ComplementarySetMap(allKeys, flatten)

}
