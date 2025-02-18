package suite000002

import (
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000002) SIT99Delete() {
	if !s.NotEmpty(s.VMID) {
		return
	}
	if err := vpsutil.DelResource(s.memberToken, s.basePath, s.VMID); !s.Nil(err) {
		return
	}
}
