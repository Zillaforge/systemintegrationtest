package vpsutil

import (
	"encoding/json"
	"fmt"
	_ "systemintegrationtest/resources/iam/configs"

	"github.com/imroc/req/v3"
	"github.com/Zillaforge/toolkits/flatten"
	"github.com/Zillaforge/toolkits/mviper"
)

func flattenJSON(body []byte) (ft map[string]interface{}, err error) {
	ft = make(map[string]interface{})
	if __err := json.Unmarshal(body, &ft); __err != nil {
		return nil, __err
	}
	return flatten.Flatten(ft, "", flatten.DotStyle)
}

func GetMemberToken() (string, error) {
	resp, err := req.R().SetBodyJsonMarshal(
		map[string]any{
			"account":  mviper.GetString("resource.vps.user"),
			"password": mviper.GetString("resource.vps.userpwd"),
		},
	).Post(ApiGW() + "/iam/api/v1/login")
	if err != nil {
		return "", err
	} else if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("[%d] %s", resp.StatusCode, string(resp.Bytes()))
	}
	flatten, err := flattenJSON(resp.Bytes())
	if err != nil {
		return "", err
	}
	return flatten["token"].(string), nil
}
