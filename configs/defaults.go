package configs

import (
	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func init() {
	mviper.SetDefault("version", "0.0.2", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", "SystemIntegrationSystem", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("dev_mode", true, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("report.template_path", "templates/report", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("report.temp_file_path", "tmp", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("tasks.enable", false, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("tasks.schedule_time", "0 0 0 * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
