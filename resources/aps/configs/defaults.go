package configs

import (
	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.aps.host", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.aps.admin_token", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.aps.x_namespace", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
