package suite000001

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"

	"github.com/Zillaforge/toolkits/mviper"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("mts", "suite000001", NewSuite000001())
}

type Suite000001 struct {
	coreSuite.BaseTestSuite

	// configuration
	cfgHost     string
	cfgJWTToken string
	cfgProjID   string

	// mts resource
	mtsResource string
}

func NewSuite000001() coreSuite.Suite {
	s := &Suite000001{}
	s.Resource = "mts"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000001) BeforeSuite000001() {
	s.cfgHost = mviper.GetString("resource.mts.host")
	s.cfgJWTToken = mviper.GetString("resource.mts.user_token")
	s.cfgProjID = mviper.GetString("resource.mts.project")

	// system user login
	// resp, err := req.R().SetBodyJsonMarshal(struct {
	// 	Account  string `json:"account"`
	// 	Password string `json:"password"`
	// }{
	// 	Account:  mviper.GetString("resource.mts.account"),
	// 	Password: mviper.GetString("resource.mts.password"),
	// }).Post(s.cfgHost + "/iam/api/v1/login")

	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(resp)
	// if resp.StatusCode != http.StatusOK {
	// 	panic("iam login failed")
	// }
	// flatten_iam, _ := s.FlattenJSON(resp.Bytes())

	// // Create user PAAT
	// resp_paat, _ := req.R().SetBearerAuthToken(flatten_iam["token"].(string)).SetBodyJsonMarshal(
	// 	struct {
	// 		Description string `json:"description"`
	// 		ExpiredAt   string `json:"expiredAt"`
	// 		Unlimited   bool   `json:"unlimited"`
	// 	}{
	// 		Description: "PAAT Token For SIT",
	// 		ExpiredAt:   "", // never expire
	// 		Unlimited:   true,
	// 	},
	// ).Post(s.cfgHost + "/iam/api/v1/personal_access_api_token")
	// fmt.Println(resp_paat)

	// flatten_paat, _ := s.FlattenJSON(resp_paat.Bytes())
	// s.mtsResource = flatten_paat["token"].(string)

}
