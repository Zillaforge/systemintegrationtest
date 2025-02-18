package suite000001

import (
	"bytes"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
)

const DefaultFile string = "dss_public_test_file"

func (s *Suite000001) SIT02PutObject() {
	var buf []byte

	uploader := s3manager.NewUploader(sess)
	_, err := uploader.Upload(&s3manager.UploadInput{
		Bucket: aws.String(DefaultBucket),
		Key:    aws.String(DefaultFile),
		Body:   bytes.NewReader(buf),
	})
	s.Nil(err)
}
