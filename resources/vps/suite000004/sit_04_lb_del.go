package suite000004

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000004) SIT04Delete() {
	if !s.NotEmpty(s.LBID) {
		return
	}
	if err := vpsutil.DelResource(s.memberToken, s.basePath, s.LBID); !s.Nil(err) {
		return
	}
}
