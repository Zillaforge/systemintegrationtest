package suite000004

import (
	"systemintegrationtest/resources/vps/vpsutil"
	"time"
)

func (s *Suite000004) SIT01Create() {
	id, err := vpsutil.CreateResource(s.memberToken, s.basePath, map[string]any{
		"name":       "sit-vps-suite4-" + time.Now().UTC().Format("20060102T150405"),
		"network_id": s.netID,
		"listeners": []map[string]any{
			{
				"name":          "listener-1",
				"protocol":      "TCP",
				"protocol_port": 22,
				"pool": map[string]any{
					"name":        "listener-1",
					"protocol":    "TCP",
					"member_port": 22,
					"method":      "ROUND_ROBIN",
				},
			},
		},
	})
	if !s.Nil(err) {
		return
	}
	s.LBID = id
	s.NotEmpty(s.LBID)
}
