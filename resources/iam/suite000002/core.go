package suite000002

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"

	"github.com/Zillaforge/toolkits/mviper"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("iam", "suite000002", NewSuite000002())
}

type Suite000002 struct {
	coreSuite.BaseTestSuite

	// configurations
	cfgHost     string
	cfgJWTToken string
	cfgProID    string
}

func NewSuite000002() coreSuite.Suite {
	s := &Suite000002{}
	s.Resource = "iam"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000002) BeforeSuite000002() {
	s.cfgHost = mviper.GetString("resource.iam.host")
	s.cfgJWTToken = mviper.GetString("resource.iam.user_token")
	s.cfgProID = mviper.GetString("resource.iam.project")
}
