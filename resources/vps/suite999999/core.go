package suite999999

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"
	"systemintegrationtest/resources/vps/vpsutil"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("vps", "suite999999", NewSuite999999())
}

type Suite999999 struct {
	coreSuite.BaseTestSuite
	basePath    string
	memberToken string
}

func (s *Suite999999) BeforeSuite999999() {
	var err error
	if s.memberToken, err = vpsutil.GetMemberToken(); !s.Nil(err) {
		return
	}
}

func NewSuite999999() coreSuite.Suite {
	s := &Suite999999{}
	s.Resource = "vps"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}
