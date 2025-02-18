package suite000004

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000004) SIT02WaitReady() {
	if !s.NotEmpty(s.LBID) {
		return
	}
	err := vpsutil.WaitStatus(
		s.memberToken, s.basePath, s.LBID,
		[]string{"ACTIVE"},
		[]string{"ERROR"},
	)
	s.Nil(err)
}
