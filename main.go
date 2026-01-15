package main

import (
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		// Create an AWS resource (S3 Bucket)
		bucket, err := s3.NewBucket(ctx, "test-org-bucket", nil)
		if err != nil {
			return err
		}
		// bucket2, err := s3.NewBucket(ctx, "test-org-bucket2", nil)
		// if err != nil {
		// 	return err
		// }

		// Export the name of the bucket
		ctx.Export("buuuckddkwwwsketNaaameeeeeee", bucket.ID())
		// ctx.Export("heybuckeeet", bucket2.ID())
		return nil
	})
}
