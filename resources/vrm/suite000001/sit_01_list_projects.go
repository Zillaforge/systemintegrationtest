package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01ListProjects() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetQueryParams(
		map[string]string{
			"limit":  "-1",
			"offset": "0",
		},
	).Get(s.cfgHost + fmt.Sprintf("/vrm/api/v1/project/%s/repositories", s.cfgProjID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^repositories.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`^repositories.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("repositories.%d.id", i),
			fmt.Sprintf("repositories.%d.name", i),
			fmt.Sprintf("repositories.%d.namespace", i),
			fmt.Sprintf("repositories.%d.operatingSystem", i),
			fmt.Sprintf("repositories.%d.description", i),
			fmt.Sprintf("repositories.%d.count", i),
			fmt.Sprintf("repositories.%d.creator.id", i),
			fmt.Sprintf("repositories.%d.creator.name", i),
			fmt.Sprintf("repositories.%d.creator.account", i),
			fmt.Sprintf("repositories.%d.project.id", i),
			fmt.Sprintf("repositories.%d.project.displayName", i),
			fmt.Sprintf("repositories.%d.createdAt", i),
			fmt.Sprintf("repositories.%d.updatedAt", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}

	}
	s.ComplementarySetMapWithSkipRegex(allKeys, flatten, []interface{}{
		`^repositories.\d+.tags*`,
	})

}
