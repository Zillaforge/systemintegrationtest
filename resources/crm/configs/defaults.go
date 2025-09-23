package configs

import (
	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.crm.host", "https://api.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.crm.user_token", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.crm.project", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
