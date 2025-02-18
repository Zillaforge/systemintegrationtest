package vpsutil

import (
	"strings"

	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.vps.debug", false, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vps.apigw", "pegasus-cloud-pegasusiam:8084", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vps.project", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vps.user", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vps.userpwd", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vps.flv_id", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vps.img_id", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vps.vol_type", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}

func ApiGW() string {
	return mviper.GetString("resource.vps.apigw")
}

func VpsV1(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return mviper.GetString("resource.vps.apigw") + "/vps/api/v1" + path
}

func VpsV1User(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = "/project/" + mviper.GetString("resource.vps.project") + path
	return VpsV1(path)
}
