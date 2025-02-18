package suite000004

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"
	"systemintegrationtest/resources/vps/vpsutil"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("vps", "suite000004", NewSuite000004())
}

type Suite000004 struct {
	coreSuite.BaseTestSuite
	basePath    string
	memberToken string
	netID       string
	LBID        string
}

func (s *Suite000004) BeforeSuite000004() {
	var err error
	if s.memberToken, err = vpsutil.GetMemberToken(); !s.Nil(err) {
		return
	} else if s.netID, err = vpsutil.FindDefaultNetID(s.memberToken); !s.Nil(err) {
		return
	}
}

func NewSuite000004() coreSuite.Suite {
	s := &Suite000004{}
	s.Resource = "vps"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	s.basePath = "loadbalancers"
	return s
}
