package suite999999

import (
	"slices"
	"strings"
	"systemintegrationtest/resources/vps/vpsutil"
	"time"
)

func (s *Suite999999) SIT02Volume() {
	vols, err := vpsutil.ListResouce[vpsutil.IDStatusReason](s.memberToken, vpsutil.ListOpts{
		Path: "volumes",
	})
	if err != nil {
		vpsutil.Debug("[volumes] list failed, e=%v", err)
		return
	}
	var (
		delFailed     = []string{}
		faildAfterDel = []string{}
		start         = time.Now()
		cnt           = 0
	)
	for _, v := range vols {
		if v.Status == "DELETING" {
			vpsutil.Debug("[volumes][%s] is DELETING", v.ID)
			continue
		}
		if e := vpsutil.DelResource(s.memberToken, "volumes", v.ID); e != nil {
			vpsutil.Debug("[volumes][%s] delete failed, e=%v", v.ID, e)
			delFailed = append(delFailed, v.ID)
		}
		cnt++
	}
	vpsutil.Debug("[volumes] cnt=%d", cnt)
	if cnt == 0 {
		return
	}
	for {
		vols, err := vpsutil.ListResouce[vpsutil.IDStatusReason](s.memberToken, vpsutil.ListOpts{
			Path: "volumes",
		})
		if err != nil {
			vpsutil.Debug("[volumes] list failed, e=%v", err)
			return
		}
		for _, v := range vols {
			if slices.Index(delFailed, v.ID) > 0 {
				return
			} else if slices.Index(faildAfterDel, v.ID) > 0 {
				return
			}
			lStatus := strings.ToLower(v.Status)
			if strings.Contains(lStatus, "error") || strings.Contains(lStatus, "failed") {
				vpsutil.Debug(
					"[volumes][%s] error after deletion, status=%s, reason=%s",
					v.ID, v.Status, v.Reason,
				)
				faildAfterDel = append(faildAfterDel, v.ID)
			}
		}
		if len(vols) <= len(delFailed)+len(faildAfterDel) {
			vpsutil.Debug("[volumes] finished, delete_failed=%d, failed_after_deletion=%d", len(delFailed), len(faildAfterDel))
			return
		} else if time.Since(start) > 3*time.Minute {
			vpsutil.Debug("[volumes] timeout")
			return
		}
		time.Sleep(10 * time.Second)
	}
}
