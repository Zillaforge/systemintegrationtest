package suite000002

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3"
)

func (s *Suite000002) SIT04DeleteBucket() {
	svc := s3.New(sess)
	_, err := svc.DeleteBucket(&s3.DeleteBucketInput{
		Bucket: aws.String(DefaultBucket),
	})
	s.Nil(err)
}
