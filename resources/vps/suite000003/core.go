package suite000003

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"
	"systemintegrationtest/resources/vps/vpsutil"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("vps", "suite000003", NewSuite000003())
}

type Suite000003 struct {
	coreSuite.BaseTestSuite
	basePath    string
	memberToken string
	flvID       string
	imgID       string
	netID       string
	SGID        string
	AsgID       string
}

func (s *Suite000003) BeforeSuite000003() {
	var err error
	if s.imgID, err = vpsutil.GetImgID(); !s.Nil(err) {
		return
	} else if s.memberToken, err = vpsutil.GetMemberToken(); !s.Nil(err) {
		return
	} else if s.flvID, err = vpsutil.GetFlvID(s.memberToken); !s.Nil(err) {
		return
	} else if s.netID, err = vpsutil.FindDefaultNetID(s.memberToken); !s.Nil(err) {
		return
	} else if s.SGID, err = vpsutil.FindOrCreateSG(s.memberToken); !s.Nil(err) {
		return
	}
}

func NewSuite000003() coreSuite.Suite {
	s := &Suite000003{}
	s.Resource = "vps"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	s.basePath = "auto_scale_groups"
	return s
}
