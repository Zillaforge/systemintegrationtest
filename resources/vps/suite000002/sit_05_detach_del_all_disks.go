package suite000002

import (
	"fmt"
	"systemintegrationtest/resources/vps/vpsutil"

	"github.com/imroc/req/v3"
)

type SvrDisk struct {
	System   bool   `json:"system"`
	VolumeID string `json:"volume_id"`
}

func (s *Suite000002) SIT05DetachAllDisksAndDel() {
	disks, err := vpsutil.ListResouce[SvrDisk](s.memberToken, vpsutil.ListOpts{
		Path:       fmt.Sprintf("/%s/%s/volumes", s.basePath, s.VMID),
		ExtractKey: "disks",
	})
	if !s.Nil(err) {
		return
	}
	detachedIDs := []string{}
	for _, d := range disks {
		if d.System {
			continue
		}
		var resp *req.Response
		if resp, err = req.R().SetBearerAuthToken(s.memberToken).
			Delete(vpsutil.VpsV1User("/servers/" + s.VMID + "/volumes/" + d.VolumeID)); err != nil {
			s.Errorf("detach vol: %v", err)
			return
		} else if resp.StatusCode/100 != 2 {
			s.Errorf("detach vol: [%d] %s", resp.StatusCode, string(resp.Bytes()))
			return
		}
		vpsutil.Debug("[volumes][%s] detached", d.VolumeID)
		detachedIDs = append(detachedIDs, d.VolumeID)
	}
	for _, id := range detachedIDs {
		if err := vpsutil.WaitStatus(s.memberToken, "volumes", id, []string{"available"}, []string{"error", "in-use"}); err != nil {
			vpsutil.Debug("[volumes][detach][%d] %v", id, err)
		} else {
			if err := vpsutil.DelResource(s.memberToken, "volumes", id); err != nil {
				vpsutil.Debug("[volumes][delete][%d] %v", id, err)
			}
		}
	}
}
