package suite000001

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/Zillaforge/toolkits/mviper"
)

//go:embed README.md
var readme string
var sess *session.Session

func init() {
	coreSuite.AddSuite("des", "suite000001", NewSuite000001())
}

type Suite000001 struct {
	coreSuite.BaseTestSuite
}

func NewSuite000001() coreSuite.Suite {
	s := &Suite000001{}
	s.Resource = "des"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}

func (s *Suite000001) BeforeSuite000001() {

	addr := mviper.GetString("resource.des.public_host")
	sess = session.Must(session.NewSession(&aws.Config{
		Region:      aws.String(mviper.GetString("resource.des.region")),
		Endpoint:    &addr,
		Credentials: credentials.NewStaticCredentials(mviper.GetString("resource.des.access"), mviper.GetString("resource.des.secret"), ""),
		// LogLevel:         aws.LogLevel(aws.LogDebugWithHTTPBody),
		DisableSSL:       aws.Bool(true),
		S3ForcePathStyle: aws.Bool(true),
	}))

	// tr := &http.Transport{
	// 	TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	// }
	// httpclient := &http.Client{Transport: tr}
	// var reqdConfig aws.Config = aws.Config{
	// 	Region:      aws.String(mviper.GetString("resource.des.region")),
	// 	Endpoint:    &addr,
	// 	Credentials: credentials.NewStaticCredentials(mviper.GetString("resource.des.access"), mviper.GetString("resource.des.secret"), ""),
	// 	// LogLevel:         aws.LogLevel(aws.LogDebugWithHTTPBody),
	// 	// DisableSSL:       aws.Bool(true),
	// 	S3ForcePathStyle: aws.Bool(true),
	// 	HTTPClient:       httpclient,
	// }
	// // p:= &reqdConfig
	// // q := p.WithDisableSSL(true)

	// sess = session.Must(session.NewSessionWithOptions(session.Options{
	// 	Config: reqdConfig,
	// }))

}
