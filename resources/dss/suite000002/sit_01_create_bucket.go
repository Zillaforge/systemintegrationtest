package suite000002

import (
	"fmt"
	"net/url"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/service/s3"
)

const DefaultBucket string = "dssprivatetestbucket"

func (s *Suite000002) SIT01CreateBucket() {
	svc := s3.New(sess)
	_, err := svc.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(DefaultBucket),
	})
	if err != nil {
		if awsErr, ok := err.(awserr.RequestFailure); ok {
			fmt.Printf("AWS Error: %s - %s\n", awsErr.Code(), awsErr.Message())
		} else if urlErr, ok := err.(*url.Error); ok {
			fmt.Printf("URL Error: %s\n", urlErr.Error())
		} else {
			fmt.Printf("Error: %s\n", err.Error())
		}
	}
	s.Nil(err)

}
