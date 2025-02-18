package core

import (
	"bytes"
	"io"

	"github.com/aws/aws-sdk-go/aws/request"
	"github.com/aws/aws-sdk-go/service/s3"
)

func (b *BaseTestSuite) S3RetrieveResponseBody(svc *s3.S3, bs *[]byte) {
	svc.Handlers.ValidateResponse.SetFrontNamed(request.NamedHandler{
		Name: "pegasit.RetrieveResponse",
		Fn: func(r *request.Request) {
			b, _ := io.ReadAll(r.HTTPResponse.Body)
			r.HTTPResponse.Body = io.NopCloser(bytes.NewBuffer(b))
			if bs != nil {
				*bs = b
			}
		},
	})
}

func (s *BaseTestSuite) RegexLength(rx string, flatten map[string]interface{}) int {
	i := 0
	for k := range flatten {
		if matchRegexp(rx, k) {
			i++
		}
	}
	return i
}
