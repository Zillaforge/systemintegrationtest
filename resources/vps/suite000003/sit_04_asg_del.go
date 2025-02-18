package suite000003

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000003) SIT04Delete() {
	if !s.NotEmpty(s.AsgID) {
		return
	}
	if err := vpsutil.DelResource(s.memberToken, s.basePath, s.AsgID); !s.Nil(err) {
		return
	}
}
