package configs

import (
	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.ats.host", "https://api.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.ats.user_token", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.ats.project", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}