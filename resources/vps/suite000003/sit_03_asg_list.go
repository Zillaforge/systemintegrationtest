package suite000003

import (
	"slices"
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000003) SIT03List() {
	out, err := vpsutil.ListResouceIDs(s.memberToken, s.basePath)
	if !s.Nil(err) {
		return
	}
	if s.AsgID != "" && slices.Index(out, s.AsgID) < 0 {
		s.Errorf("ID not existed in list output")
	}
}
