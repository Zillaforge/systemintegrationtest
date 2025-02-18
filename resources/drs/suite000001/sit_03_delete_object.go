package suite000001

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3"
)

func (s *Suite000001) SIT03DeleteObject() {
	svc := s3.New(sess)
	_, err := svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(DefaultBucket),
		Key:    aws.String(DefaultFile),
	})
	s.Nil(err)
}
