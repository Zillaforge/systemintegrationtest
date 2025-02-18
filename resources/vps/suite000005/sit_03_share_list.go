package suite000005

import (
	"slices"
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000005) SIT03List() {
	out, err := vpsutil.ListResouceIDs(s.memberToken, s.basePath)
	if !s.Nil(err) {
		return
	}
	if s.ShareID != "" && slices.Index(out, s.ShareID) < 0 {
		s.Errorf("ID not existed in list output")
	}
}
