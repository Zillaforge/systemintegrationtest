package suite999999

import (
	"fmt"
	"slices"
	"strings"
	"systemintegrationtest/resources/vps/vpsutil"
	"time"
)

func (s *Suite999999) SIT01Top() {
	var (
		allResources = []string{
			"servers", "auto_scale_groups", "loadbalancers", "shares",
		}
		extractKeyMap = map[string]string{
			"loadbalancers": "load_balancers",
		}
		resourceMap = map[string][]vpsutil.IDStatusReason{}
		doList      = func(resource string) []vpsutil.IDStatusReason {
			ek := extractKeyMap[resource]
			if ek == "" {
				ek = resource
			}
			out, err := vpsutil.ListResouce[vpsutil.IDStatusReason](s.memberToken, vpsutil.ListOpts{
				Path: resource, ExtractKey: ek,
			})
			if err != nil {
				vpsutil.Debug("[top][%s] list failed,e=%v", resource, err)
			}
			return out
		}
		listAll = func(force bool) int {
			for _, resource := range allResources {
				if force {
					resourceMap[resource] = doList(resource)
				} else if ids := resourceMap[resource]; len(ids) > 0 {
					resourceMap[resource] = doList(resource)
				}
			}
			msg := "[top][list]"
			if force {
				msg += "[force]"
			}
			totalCnt := 0
			for k, v := range resourceMap {
				if totalCnt == 0 {
					msg += fmt.Sprintf(" %s=%d", k, len(v))
				} else {
					msg += fmt.Sprintf(", %s=%d", k, len(v))
				}
				totalCnt += len(v)
			}
			vpsutil.Debug(msg)
			return totalCnt
		}
		start = time.Now()
	)
	var (
		cnt           = 0
		delFailed     = []string{}
		faildAfterDel = []string{}
		loopResources = func(cb func(string, vpsutil.IDStatusReason)) {
			for resource, objs := range resourceMap {
				for _, obj := range objs {
					cb(resource, obj)
				}
			}
		}
	)
	cnt = listAll(true) // query all resources
	loopResources(func(resource string, obj vpsutil.IDStatusReason) {
		if obj.Status == "DELETING" {
			return
		}
		if vpsutil.DelResource(s.memberToken, resource, obj.ID) != nil {
			delFailed = append(delFailed, obj.ID)
		}
	})
	vpsutil.Debug("[top] total=%d, delFailedCount=%d", cnt, len(delFailed))
	if cnt == len(delFailed) {
		return
	}
	for {
		cnt := listAll(false) // refresh resources
		loopResources(func(resource string, obj vpsutil.IDStatusReason) {
			if slices.Index(delFailed, obj.ID) > 0 {
				return
			} else if slices.Index(faildAfterDel, obj.ID) > 0 {
				return
			}
			lStatus := strings.ToLower(obj.Status)
			if strings.Contains(lStatus, "error") || strings.Contains(lStatus, "failed") {
				vpsutil.Debug(
					"[%s][%s] error after deletion, status=%s, reason=%s",
					resource, obj.ID, obj.Status, obj.Reason,
				)
				faildAfterDel = append(faildAfterDel, obj.ID)
			}
		})
		if cnt <= len(delFailed)+len(faildAfterDel) {
			vpsutil.Debug("[top] finished, delete_failed=%d, failed_after_deletion=%d", len(delFailed), len(faildAfterDel))
			return
		} else if time.Since(start) > 3*time.Minute {
			vpsutil.Debug("[top] timeout")
			return
		}
		time.Sleep(10 * time.Second)
	}
}
