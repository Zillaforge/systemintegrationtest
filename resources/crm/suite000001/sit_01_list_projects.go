package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01ListProjects() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).Get(s.cfgHost + fmt.Sprintf("/crm/api/v1/project/%s/repositories", s.cfgProjID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^repositories.\d*.name$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`^repositories.\d*.name$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("repositories.%d.name", i),
			fmt.Sprintf("repositories.%d.description", i),
			fmt.Sprintf("repositories.%d.artifactCount", i),
			fmt.Sprintf("repositories.%d.pullCount", i),
			fmt.Sprintf("repositories.%d.createdAt", i),
			fmt.Sprintf("repositories.%d.updatedAt", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}

	}
	s.ComplementarySetMap(allKeys, flatten)

}
