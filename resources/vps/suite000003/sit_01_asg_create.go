package suite000003

import (
	"encoding/base64"
	"systemintegrationtest/resources/vps/vpsutil"
	"time"
)

func (s *Suite000003) SIT01Create() {
	id, err := vpsutil.CreateResource(s.memberToken, s.basePath, map[string]any{
		"name":           "sit-vps-suite3-" + time.Now().UTC().Format("20060102T150405"),
		"min_size":       1,
		"max_size":       2,
		"threshold_up":   80,
		"threshold_down": 40,
		"metric":         "cpu",
		"flavor_id":      s.flvID,
		"image_id":       s.imgID,
		"network_id":     s.netID,
		"sg_ids":         []string{s.SGID},
		"password":       base64.StdEncoding.EncodeToString([]byte("password")),
	})
	if !s.Nil(err) {
		return
	}
	s.AsgID = id
	s.NotEmpty(s.AsgID)
}
