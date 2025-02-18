package suite000002

import (
	"fmt"
	"systemintegrationtest/resources/vps/vpsutil"
	"time"

	"github.com/imroc/req/v3"
)

func (s *Suite000002) SIT04CreateVolAndAttach() {
	id, err := vpsutil.CreateResource(s.memberToken, "volumes", map[string]any{
		"name": "data-vol-sit-vps-suite2-" + time.Now().UTC().Format("20060102T150405"),
		"size": 1,
		"type": s.volType,
	})
	if !s.Nil(err) {
		return
	} else if !s.NotEmpty(id) {
		return
	}
	err = vpsutil.WaitStatus(s.memberToken, "volumes", id, []string{"available"}, []string{"error"})
	if !s.Nil(err) {
		return
	}
	resp, err := req.R().SetBearerAuthToken(s.memberToken).
		Post(vpsutil.VpsV1User("/servers/" + s.VMID + "/volumes/" + id))
	if err != nil {
		s.Errorf("attach vol: %v", err)
		return
	} else if resp.StatusCode/100 != 2 {
		s.Errorf(fmt.Sprintf("attach vol: [%d] %s", resp.StatusCode, string(resp.Bytes())))
		return
	}
	vpsutil.Debug("volume was attached to server")
	err = vpsutil.WaitStatus(s.memberToken, "volumes", id, []string{"in-use"}, []string{"error", "available"})
	if !s.Nil(err) {
		return
	}
}
