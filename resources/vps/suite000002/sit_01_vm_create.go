package suite000002

import (
	"encoding/base64"
	"systemintegrationtest/resources/vps/vpsutil"
	"time"
)

func (s *Suite000002) SIT01Create() {
	name := "sit-vps-suite2-" + time.Now().UTC().Format("20060102T150405")
	id, err := vpsutil.CreateResource(s.memberToken, s.basePath, map[string]any{
		"name":      name,
		"flavor_id": s.flvID,
		"image_id":  s.imgID,
		"nics": []map[string]any{{
			"network_id": s.netID,
			"sg_ids":     []string{s.SGID},
		}},
		"volumes": []map[string]any{{
			"name": "create_with_" + name,
			"size": 1,
			"type": s.volType,
		}},
		"password": base64.StdEncoding.EncodeToString([]byte("password")),
	})
	if !s.Nil(err) {
		return
	}
	s.VMID = id
	s.NotEmpty(s.VMID)
}
