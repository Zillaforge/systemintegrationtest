package suite000004

import (
	"slices"
	"systemintegrationtest/resources/vps/vpsutil"
)

func (s *Suite000004) SIT03List() {
	out, err := vpsutil.ListResouceIDsWithExtractKey(s.memberToken, s.basePath, "load_balancers")
	if !s.Nil(err) {
		return
	}
	if s.LBID != "" && slices.Index(out, s.LBID) < 0 {
		s.Errorf("ID not existed in list output")
	}
}
