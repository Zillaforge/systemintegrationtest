package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01ListResources() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetHeader("X-Namespace", s.cfgNamespace).SetQueryParams(
		map[string]string{
			"limit":  "-1",
			"offset": "0",
		},
	).Get(s.cfgHost + fmt.Sprintf("/rds/api/v1/project/%s/resources", s.cfgProjID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, _err := s.FlattenJSON(resp.Bytes())
	s.Nil(_err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^resources.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`resources.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("resources.%d.id", i),
			fmt.Sprintf("resources.%d.name", i),
			fmt.Sprintf("resources.%d.description", i),
			fmt.Sprintf("resources.%d.namespace", i),
			fmt.Sprintf("resources.%d.transferring", i),
			fmt.Sprintf("resources.%d.pullImageProgress", i),
			fmt.Sprintf("resources.%d.provider", i),
			fmt.Sprintf("resources.%d.type", i),
			fmt.Sprintf("resources.%d.scheme", i),
			fmt.Sprintf("resources.%d.status", i),
			fmt.Sprintf("resources.%d.uri", i),
			fmt.Sprintf("resources.%d.projectId", i),
			fmt.Sprintf("resources.%d.userId", i),
			fmt.Sprintf("resources.%d.expiredAt", i),
			fmt.Sprintf("resources.%d.createdAt", i),
			fmt.Sprintf("resources.%d.updatedAt", i),
			fmt.Sprintf("resources.%d.capacity.bytes", i),
			fmt.Sprintf("resources.%d.capacity.count", i),
			fmt.Sprintf("resources.%d.capacity.sizeless", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}
	}

	s.ComplementarySetMap(allKeys, flatten)
}
