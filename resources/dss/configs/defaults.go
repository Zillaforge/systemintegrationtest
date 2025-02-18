package configs

import (
	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.dss.public_host", "https://storage.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.dss.private_host", "https://storage.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.dss.region", "default", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.dss.access", "HQXB5PUJU4W8CSOFPIUWOSGU", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.dss.secret", "w6C5U7G9FrcCFBePzgkIq739uJ3nUiOr7Du7Ggwk", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
