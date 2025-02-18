package suite000002

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"
	"systemintegrationtest/resources/vps/vpsutil"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("vps", "suite000002", NewSuite000002())
}

type Suite000002 struct {
	coreSuite.BaseTestSuite
	basePath    string
	memberToken string
	flvID       string
	imgID       string
	netID       string
	volType     string
	SGID        string
	VMID        string
}

func (s *Suite000002) BeforeSuite000002() {
	var err error
	if s.imgID, err = vpsutil.GetImgID(); !s.Nil(err) {
		return
	} else if s.volType, err = vpsutil.GetVolType(); !s.Nil(err) {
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

func NewSuite000002() coreSuite.Suite {
	s := &Suite000002{}
	s.Resource = "vps"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	s.basePath = "servers"
	return s
}
