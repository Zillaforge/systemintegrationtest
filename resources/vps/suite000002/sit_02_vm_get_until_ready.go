package suite000002

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

type svr struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"status_reason"`
}

func (s *Suite000002) SIT02WaitReady() {
	if !s.NotEmpty(s.VMID) {
		return
	}
	err := vpsutil.WaitStatus(
		s.memberToken, s.basePath, s.VMID,
		[]string{"ACTIVE"},
		[]string{"ERROR"},
	)
	if !s.Nil(err) {
		return
	}
}
