package suite000005

import (
	"systemintegrationtest/resources/vps/vpsutil"
	"time"
)

func (s *Suite000005) SIT01Create() {
	id, err := vpsutil.CreateResource(s.memberToken, s.basePath, map[string]any{
		"name":       "sit-vps-suite5-" + time.Now().UTC().Format("20060102T150405"),
		"network_id": s.netID,
		"size":       1,
	})
	if !s.Nil(err) {
		return
	}
	s.ShareID = id
	s.NotEmpty(s.ShareID)
}
