package configs

import (
	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.vrm.host", "https://api.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vrm.user_token", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.vrm.project", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
