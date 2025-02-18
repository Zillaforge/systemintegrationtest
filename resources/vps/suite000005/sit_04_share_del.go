package suite000005

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000005) SIT04Delete() {
	if !s.NotEmpty(s.ShareID) {
		return
	}
	if err := vpsutil.DelResource(s.memberToken, s.basePath, s.ShareID); !s.Nil(err) {
		return
	}
}
