package suite000001

import (
	_ "embed"
	"fmt"
	coreSuite "systemintegrationtest/resources/core"
	"time"

	"pegasus-cloud.com/aes/toolkits/mviper"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("cks", "suite000001", NewSuite000001())
}

type Suite000001 struct {
	coreSuite.BaseTestSuite

	// configurations
	cfgHost                  string
	cfgJWTToken              string
	cfgProjectID             string
	cfgXAvailabilityDistrict string
	// cks
	sitClusterName    string
	sitDisplayName    string
	sitDescription    string
	sitClusterID      string
	sitNodegroupName  string
	sitNodegroupID    string
	k8sVersion        string
	upgradeK8sVersion string
}

func NewSuite000001() coreSuite.Suite {
	s := &Suite000001{}
	s.Resource = "cks"
	s.sitDisplayName = "sitDisplayName"
	s.sitClusterName = fmt.Sprintf("sit-%s", time.Now().Format("20060102150405"))
	s.sitDescription = "sitDescription"
	s.sitNodegroupName = fmt.Sprintf("sit-vm-%s", time.Now().Format("20060102150405"))
	s.k8sVersion = "1.29.5"
	s.upgradeK8sVersion = "1.30.4"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000001) BeforeSuite000001() {
	// set parameter
	s.cfgHost = mviper.GetString("resource.cks.host")
	s.cfgXAvailabilityDistrict = mviper.GetString("resource.cks.x_availability_district")
	s.cfgProjectID = mviper.GetString("resource.cks.project_id")
	s.cfgJWTToken = mviper.GetString("resource.cks.user_token")
}

func (s *Suite000001) AfterSuite000001() {
}
