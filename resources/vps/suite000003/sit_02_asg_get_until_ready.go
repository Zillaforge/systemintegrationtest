package suite000003

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000003) SIT02WaitReady() {
	if !s.NotEmpty(s.AsgID) {
		return
	}
	err := vpsutil.WaitStatus(
		s.memberToken, s.basePath, s.AsgID,
		[]string{"ACTIVE"},
		[]string{"FAILED"},
	)
	s.Nil(err)
}
