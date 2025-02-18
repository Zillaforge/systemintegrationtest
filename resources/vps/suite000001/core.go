package suite000001

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"
	"systemintegrationtest/resources/vps/vpsutil"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("vps", "suite000001", NewSuite000001())
}

type Suite000001 struct {
	coreSuite.BaseTestSuite
	memberToken string
}

func (s *Suite000001) BeforeSuite000001() {
	var err error
	s.memberToken, err = vpsutil.GetMemberToken()
	s.Nil(err)
}

func NewSuite000001() coreSuite.Suite {
	s := &Suite000001{}
	s.Resource = "vps"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}
