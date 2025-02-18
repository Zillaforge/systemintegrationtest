package suite000001

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"

	"pegasus-cloud.com/aes/toolkits/mviper"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("crm", "suite000001", NewSuite000001())
}

type Suite000001 struct {
	coreSuite.BaseTestSuite

	// configuration
	cfgHost     string
	cfgJWTToken string
	cfgProjID   string
}

func NewSuite000001() coreSuite.Suite {
	s := &Suite000001{}
	s.Resource = "crm"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000001) BeforeSuite000001() {
	s.cfgHost = mviper.GetString("resource.crm.host")
	s.cfgJWTToken = mviper.GetString("resource.crm.user_token")
	s.cfgProjID = mviper.GetString("resource.crm.project")
}
