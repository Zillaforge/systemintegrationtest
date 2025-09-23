package suite000001

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"

	"github.com/Zillaforge/toolkits/mviper"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("iam", "suite000001", NewSuite000001())
}

type Suite000001 struct {
	coreSuite.BaseTestSuite

	// configurations
	cfgHost     string
	cfgJWTToken string
}

func NewSuite000001() coreSuite.Suite {
	s := &Suite000001{}
	s.Resource = "iam"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000001) BeforeSuite000001() {
	s.cfgHost = mviper.GetString("resource.iam.host")
	s.cfgJWTToken = mviper.GetString("resource.iam.user_token")
}
