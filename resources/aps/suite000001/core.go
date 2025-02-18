package suite000001

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"

	"pegasus-cloud.com/aes/toolkits/mviper"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("aps", "suite000001", NewSuite000001())
}

type Suite000001 struct {
	coreSuite.BaseTestSuite

	// configurations
	cfgAPSHost    string
	cfgJWTToken   string
	cfgXNamespace string
}

func NewSuite000001() coreSuite.Suite {
	s := &Suite000001{}
	s.Resource = "aps"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000001) BeforeSuite000001() {
	// set parameter
	s.cfgAPSHost = mviper.GetString("resource.aps.host")
	s.cfgXNamespace = mviper.GetString("resource.aps.x_namespace")
	s.cfgJWTToken = mviper.GetString("resource.aps.admin_token")
}

func (s *Suite000001) AfterSuite000001() {
}
