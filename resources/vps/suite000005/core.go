package suite000005

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"
	"systemintegrationtest/resources/vps/vpsutil"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("vps", "suite000005", NewSuite000005())
}

type Suite000005 struct {
	coreSuite.BaseTestSuite
	basePath    string
	memberToken string
	netID       string
	ShareID     string
}

func (s *Suite000005) BeforeSuite000005() {
	var err error
	if s.memberToken, err = vpsutil.GetMemberToken(); !s.Nil(err) {
		return
	} else if s.netID, err = vpsutil.FindDefaultNetID(s.memberToken); !s.Nil(err) {
		return
	}
}

func NewSuite000005() coreSuite.Suite {
	s := &Suite000005{}
	s.Resource = "vps"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	s.basePath = "shares"
	return s
}
