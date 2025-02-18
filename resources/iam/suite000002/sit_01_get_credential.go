package suite000002

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

func (s *Suite000002) SIT01GetCredential() {
	resp, err := req.R().SetBearerAuthToken(s.cfgJWTToken).Get(s.cfgHost + fmt.Sprintf("/iam/api/v1/credential/project/%s/", s.cfgProID))
	s.Nil(err)
	s.NotNil(resp)
	s.Equal(http.StatusOK, resp.StatusCode)
	flatten, __err := s.FlattenJSON(resp.Bytes())
	s.Nil(__err)
	s.HasKey(flatten, "accessKey")
	s.HasKey(flatten, "secretKey")
	s.NotEmpty(flatten["accessKey"].(string))
	s.NotEmpty(flatten["secretKey"].(string))
}
