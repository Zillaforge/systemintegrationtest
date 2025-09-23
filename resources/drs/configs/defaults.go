package configs

import (
	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.drs.host", "https://release.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.drs.region", "default", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.drs.access", "HQXB5PUJU4W8CSOFPIUWOSGU", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.drs.secret", "w6C5U7G9FrcCFBePzgkIq739uJ3nUiOr7Du7Ggwk", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
