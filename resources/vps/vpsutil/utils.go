package vpsutil

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/imroc/req/v3"
	"github.com/Zillaforge/toolkits/mviper"
)

type WithID interface {
	GetID() string
}

type IDOnly struct {
	ID string `json:"id"`
}

func (obj *IDOnly) GetID() string {
	return obj.ID
}

type IDName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (obj *IDName) GetID() string {
	return obj.ID
}

type IDStatusReason struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"status_reason"`
}

func (obj *IDStatusReason) GetID() string {
	return obj.ID
}

func Debug(format string, a ...any) {
	if mviper.GetBool("resource.vps.debug") {
		fmt.Printf(format+"\n", a...)
	}
}

func GetFlvID(token string) (out string, err error) {
	out = mviper.GetString("resource.vps.flv_id")
	if out == "" {
		err = fmt.Errorf("flv_id is not configured")
		return
	}
	var resp *req.Response
	if resp, err = req.R().SetBearerAuthToken(token).Get(VpsV1User("/flavors/" + out)); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	return
}

func GetImgID() (out string, err error) {
	out = mviper.GetString("resource.vps.img_id")
	if out == "" {
		err = fmt.Errorf("img_id is not configured")
	}
	return
}

func GetVolType() (out string, err error) {
	out = mviper.GetString("resource.vps.vol_type")
	if out == "" {
		err = fmt.Errorf("vol_type is not configured")
	}
	return
}

func FindDefaultNetID(token string) (out string, err error) {
	var resp *req.Response
	if resp, err = req.R().SetBearerAuthToken(token).Get(VpsV1User("/networks")); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	body := struct {
		Networks []IDName `json:"networks"`
	}{}
	if err = json.Unmarshal(resp.Bytes(), &body); err != nil {
		return
	}
	for _, n := range body.Networks {
		if strings.Contains(strings.ToLower(n.Name), "default") {
			out = n.ID
			break
		}
	}
	if out == "" {
		err = fmt.Errorf("default network not found")
	} else {
		Debug("network_id=%s", out)
	}
	return
}

func findSG(token string) (out string, err error) {
	var resp *req.Response
	if resp, err = req.R().SetBearerAuthToken(token).Get(VpsV1User("/security_groups")); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	body := struct {
		SGs []IDOnly `json:"security_groups"`
	}{}
	if err = json.Unmarshal(resp.Bytes(), &body); err != nil {
		return
	}
	if len(body.SGs) > 0 {
		out = body.SGs[0].ID
		Debug("find sg, id=%s", out)
	}
	return
}

func createSG(token string) (out string, err error) {
	var resp *req.Response
	if resp, err = req.R().SetBearerAuthToken(token).SetBody(map[string]any{
		"name": "sit-vps-" + time.Now().UTC().Format("20060102T150405"),
		"rules": []map[string]any{
			{
				"direction":   "egress",
				"protocol":    "any",
				"remote_cidr": "0.0.0.0/0",
			},
		},
	}).Post(VpsV1User("/security_groups")); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	body := IDOnly{}
	if err = json.Unmarshal(resp.Bytes(), &body); err != nil {
		return
	}
	out = body.ID
	Debug("create sg, id=%s", out)
	return
}

func FindOrCreateSG(token string) (out string, err error) {
	if out, err = findSG(token); err != nil || out != "" {
		return
	}
	out, err = createSG(token)
	return
}

type ListOpts struct {
	Path       string
	ExtractKey string
}

func ListResouce[T any](token string, opt ListOpts) (out []T, err error) {
	if opt.ExtractKey == "" {
		opt.ExtractKey = opt.Path
	}
	var resp *req.Response
	if resp, err = req.R().
		SetBearerAuthToken(token).
		Get(
			VpsV1User("/" + opt.Path),
		); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	body := map[string]any{}
	if err = json.Unmarshal(resp.Bytes(), &body); err != nil {
		return
	} else if arr, ok := body[opt.ExtractKey]; !ok {
		err = fmt.Errorf("response.%s not existed", opt.ExtractKey)
		return
	} else {
		var bv []byte
		if bv, err = json.Marshal(arr); err != nil {
			return
		}
		err = json.Unmarshal(bv, &out)
	}
	return
}

func ListResouceIDs(token, path string) (out []string, err error) {
	var idnames []IDOnly
	if idnames, err = ListResouce[IDOnly](token, ListOpts{
		Path: path,
	}); err == nil {
		for _, obj := range idnames {
			out = append(out, obj.ID)
		}
	}
	return
}

func ListResouceIDsWithExtractKey(token, path, extractKey string) (out []string, err error) {
	var idnames []IDOnly
	if idnames, err = ListResouce[IDOnly](token, ListOpts{
		Path:       path,
		ExtractKey: extractKey,
	}); err == nil {
		for _, obj := range idnames {
			out = append(out, obj.ID)
		}
	}
	return
}

func waitResourceGone(token, key, id string, statusChecker func(status string) error) (err error) {
	var (
		path = VpsV1User(fmt.Sprintf("/%s/%s", key, id))
		resp *req.Response
	)
	start := time.Now()
	for {
		if resp, err = req.R().SetBearerAuthToken(token).Get(path); err != nil {
			return
		} else if resp.StatusCode == 404 {
			Debug("[%s][%s] deleted", key, id)
			return
		} else if resp.StatusCode != 200 {
			err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
			return
		}
		if statusChecker != nil {
			out := IDStatusReason{}
			if err = json.Unmarshal(resp.Bytes(), &out); err != nil {
				return
			}
			Debug("[%s][%s] still existed, status=%s", key, id, out.Status)
			if err = statusChecker(out.Status); err != nil {
				return
			}

		} else {
			Debug("[%s][%s] still existed", key, id)
		}
		if time.Since(start) > 3*time.Minute {
			err = fmt.Errorf("wait resouce gone timeout, key=%s, id=%s", key, id)
			return
		}
		time.Sleep(8 * time.Second)
	}
}

func DelResource(token, key, id string) (err error) {
	var (
		path = VpsV1User(fmt.Sprintf("/%s/%s", key, id))
		resp *req.Response
	)
	defer func() {
		if err != nil {
			Debug("[%s][%s] delete failed, e=%v", key, id, err)
		} else {
			Debug("[%s][%s] delete accepted", key, id)
		}
	}()
	if resp, err = req.R().SetBearerAuthToken(token).Delete(path); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	return
}

func DelResourceAndWait(token, key, id string, statusChecker func(status string) error) (err error) {
	if err = DelResource(token, key, id); err == nil {
		err = waitResourceGone(token, key, id, statusChecker)
	}
	return
}

func CreateResource(token, key string, body any) (id string, err error) {
	var resp *req.Response
	if resp, err = req.R().SetBearerAuthToken(token).SetBody(body).Post(VpsV1User("/" + key)); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	out := IDOnly{}
	if err = json.Unmarshal(resp.Bytes(), &out); err == nil {
		id = out.ID
		Debug("[%s][%s] created", key, id)
		return
	}
	return
}

func GetResource[T WithID](token, key, id string) (out T, err error) {
	var resp *req.Response
	if resp, err = req.R().
		SetBearerAuthToken(token).
		Get(
			VpsV1User(fmt.Sprintf("/%s/%s", key, id)),
		); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	err = json.Unmarshal(resp.Bytes(), &out)
	return
}

func getWithStatus(token, key, id string) (out IDStatusReason, err error) {
	var resp *req.Response
	if resp, err = req.R().
		SetBearerAuthToken(token).
		Get(
			VpsV1User(fmt.Sprintf("/%s/%s", key, id)),
		); err != nil {
		return
	} else if resp.StatusCode/100 != 2 {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
		return
	}
	err = json.Unmarshal(resp.Bytes(), &out)
	return
}

func WaitStatus(token, key, id string, okStatus, failedStatus []string) error {
	start := time.Now()
	for {
		out, err := getWithStatus(token, key, id)
		if err != nil {
			return err
		}
		Debug("[%s][%s] status=%s, ok=%+v, failed=%+v", key, id, out.Status, okStatus, failedStatus)
		if slices.Index(okStatus, out.Status) >= 0 {
			return nil
		} else if slices.Index(failedStatus, out.Status) >= 0 {
			return fmt.Errorf("resource into failed status, reason=" + out.Reason)
		}
		if time.Since(start) > 3*time.Minute {
			return fmt.Errorf("[%s][%s] wait status timeout", key, id)
		}
		time.Sleep(8 * time.Second)
	}
}
