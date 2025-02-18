package suite000001

import (
	"systemintegrationtest/resources/vps/vpsutil"

	"github.com/imroc/req/v3"
)

func (s *Suite000001) SIT01Version() {
	resp, err := req.R().SetBearerAuthToken(s.memberToken).Get(vpsutil.VpsV1("/version"))
	if !s.Nil(err) {
		return
	}
	s.NotNil(resp)
}
