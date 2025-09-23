package configs

import (
	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func init(){
	// mviper.SetDefault("resource.mts.account", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	// mviper.SetDefault("resource.mts.password", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.mts.host", "https://api.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.mts.user_token", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.mts.project", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}