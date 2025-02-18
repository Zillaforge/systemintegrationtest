package suite000002

import (
	"slices"
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000002) SIT03List() {
	out, err := vpsutil.ListResouceIDs(s.memberToken, s.basePath)
	if !s.Nil(err) {
		return
	}
	if s.VMID != "" && slices.Index(out, s.VMID) < 0 {
		s.Errorf("ID not existed in list output")
	}
}
