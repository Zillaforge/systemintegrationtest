package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01ListProjects() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).Get(s.cfgHost + "/iam/api/v1/projects")
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^projects.\d*.project.projectId$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`^projects.\d*.project.projectId$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("projects.%d.project.projectId", i),
			fmt.Sprintf("projects.%d.project.displayName", i),
			fmt.Sprintf("projects.%d.project.description", i),
			fmt.Sprintf("projects.%d.project.namespace", i),
			fmt.Sprintf("projects.%d.project.frozen", i),
			fmt.Sprintf("projects.%d.project.createdAt", i),
			fmt.Sprintf("projects.%d.project.updatedAt", i),
			fmt.Sprintf("projects.%d.globalPermissionId", i),
			fmt.Sprintf("projects.%d.userPermissionId", i),
			fmt.Sprintf("projects.%d.frozen", i),
			fmt.Sprintf("projects.%d.tenantRole", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}

	}
	s.ComplementarySetMapWithSkipRegex(allKeys, flatten, []interface{}{
		`^projects.\d+.extra*`,
		`^projects.\d+.userPermission.*`,
		`^projects.\d+.globalPermission.*`,
		`^projects.\d+.project.extra*`,
	})

}
