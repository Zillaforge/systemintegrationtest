package suite000002

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000002) SIT01ListTasks() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).SetHeader("X-Namespace", s.cfgNamespace).SetQueryParams(
		map[string]string{
			"limit":  "-1",
			"offset": "0",
		},
	).Get(s.cfgHost + fmt.Sprintf("/rds/api/v1/project/%s/tasks", s.cfgProjID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, _err := s.FlattenJSON(resp.Bytes())
	s.Nil(_err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^tasks.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`tasks.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("resources.%d.id", i),
			fmt.Sprintf("resources.%d.name", i),
			fmt.Sprintf("resources.%d.description", i),
			fmt.Sprintf("resources.%d.command", i),
			fmt.Sprintf("resources.%d.environments", i),
			fmt.Sprintf("resources.%d.flavorId", i),
			fmt.Sprintf("resources.%d.namespace", i),
			fmt.Sprintf("resources.%d.outputMountPaths", i),
			fmt.Sprintf("resources.%d.provider", i),
			fmt.Sprintf("resources.%d.projectId", i),
			fmt.Sprintf("resources.%d.skeletonId", i),
			fmt.Sprintf("resources.%d.user.id", i),
			fmt.Sprintf("resources.%d.user.account", i),
			fmt.Sprintf("resources.%d.user.displayName", i),
			fmt.Sprintf("resources.%d.webhook", i),
			fmt.Sprintf("resources.%d.createdAt", i),
			fmt.Sprintf("resources.%d.updatedAt", i),
			fmt.Sprintf("resources.%d.status", i),
			fmt.Sprintf("resources.%d.count", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}
	}

	s.ComplementarySetMap(allKeys, flatten)
}