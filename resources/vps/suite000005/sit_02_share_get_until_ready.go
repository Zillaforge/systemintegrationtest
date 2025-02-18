package suite000005

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000005) SIT02WaitReady() {
	if !s.NotEmpty(s.ShareID) {
		return
	}
	err := vpsutil.WaitStatus(
		s.memberToken, s.basePath, s.ShareID,
		[]string{"available"},
		[]string{"error"},
	)
	s.Nil(err)
}
