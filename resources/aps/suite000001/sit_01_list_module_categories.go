package suite000001

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01ListModuleCategories() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).
		Get(s.cfgAPSHost + "/aps/api/v1/admin/module-categories")
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "total")
	total := s.RegexLength(`^moduleCategories.\d*.id$`, flatten)
	s.Equal(int(flatten["total"].(float64)), total)
	allKeys := []string{
		"total",
	}
	for i := 0; i < s.RegexLength(`^moduleCategories.\d*.id$`, flatten); i++ {
		keys := []string{
			fmt.Sprintf("moduleCategories.%d.id", i),
			fmt.Sprintf("moduleCategories.%d.name", i),
			fmt.Sprintf("moduleCategories.%d.description", i),
			fmt.Sprintf("moduleCategories.%d.creator.id", i),
			fmt.Sprintf("moduleCategories.%d.creator.name", i),
			fmt.Sprintf("moduleCategories.%d.creator.account", i),
			fmt.Sprintf("moduleCategories.%d.createdAt", i),
			fmt.Sprintf("moduleCategories.%d.updatedAt", i),
			fmt.Sprintf("moduleCategories.%d.moduleCount", i),
		}
		allKeys = append(allKeys, keys...)
		for _, k := range keys {
			s.HasKey(flatten, k)
		}
	}
	s.ComplementarySetMap(allKeys, flatten)
}
