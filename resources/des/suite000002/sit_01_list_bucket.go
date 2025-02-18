package suite000002

import (
	"fmt"
	"net/url"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/service/s3"
)

const DefaultFile string = "des"

func (s *Suite000002) SIT01ListBuckets() {
	svc := s3.New(sess)

	// List buckets
	result, err := svc.ListBuckets(&s3.ListBucketsInput{})
	if err != nil {
		if awsErr, ok := err.(awserr.RequestFailure); ok {
			fmt.Printf("AWS Error: %s - %s\n", awsErr.Code(), awsErr.Message())
		} else if urlErr, ok := err.(*url.Error); ok {
			fmt.Printf("URL Error: %s\n", urlErr.Error())
		} else {
			fmt.Printf("Error: %s\n", err.Error())
		}
		s.Nil(err)
		return
	}

	// Print all bucket names
	fmt.Println("S3 Buckets:")
	for _, bucket := range result.Buckets {
		fmt.Printf("* %s\n", aws.StringValue(bucket.Name))
	}

	s.Nil(err)
}
