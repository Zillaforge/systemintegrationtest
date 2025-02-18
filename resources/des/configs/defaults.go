package configs

import (
	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func init() {
	mviper.SetDefault("resource.des.public_host", "https://exchange.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.des.private_host", "https://exchange.trusted-cloud.nchc.org.stg", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.des.region", "default", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.des.access", "HQXB5PUJU4W8CSOFPIUWOSGU", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("resource.des.secret", "w6C5U7G9FrcCFBePzgkIq739uJ3nUiOr7Du7Ggwk", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
