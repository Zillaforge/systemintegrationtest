package suite000002

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"

	"pegasus-cloud.com/aes/toolkits/mviper"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("rds", "suite000002", NewSuite000002())
}

type Suite000002 struct {
	coreSuite.BaseTestSuite

	// configuration
	cfgHost      string
	cfgJWTToken  string
	cfgNamespace string
	cfgProjID    string
}

func NewSuite000002() coreSuite.Suite {
	s := &Suite000002{}
	s.Resource = "rds"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000002) BeforeSuite000002() {
	s.cfgHost = mviper.GetString("resource.rds.host")
	s.cfgNamespace = mviper.GetString("resource.rds.namespace")
	s.cfgJWTToken = mviper.GetString("resource.rds.user_token")
	s.cfgProjID = mviper.GetString("resource.rds.project")
}
