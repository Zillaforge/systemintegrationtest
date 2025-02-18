package suite000002

import (
	"bytes"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
)

const DefaultFile string = "dss_private_test_file"

func (s *Suite000002) SIT02PutObject() {
	var buf []byte

	uploader := s3manager.NewUploader(sess)
	_, err := uploader.Upload(&s3manager.UploadInput{
		Bucket: aws.String(DefaultBucket),
		Key:    aws.String(DefaultFile),
		Body:   bytes.NewReader(buf),
	})
	s.Nil(err)
}
