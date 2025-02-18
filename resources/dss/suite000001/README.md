# [Suite 00001] Create/Delete Bucket and Upload/Delete Object

## Requirements
1. Config `resource.dss.publicHost` : dss server address
2. Config `resource.dss.region` : region
3. Config `resource.dss.access` : user access key
4. Config `resource.dss.secret` : user secret key


## Description
測試 data storage service 在 cloud storage 上的檔案傳輸功能


## Steps
1. [SIT-01] Call `createBucket` API to create a new bucket in S3
2. [SIT-02] Call `putObject` API to upload a object file to the bucket
3. [SIT-03] Call `deleteObject` API to remove uploaded files from the bucket
4. [SIT-04] Call `deleteBucket` API to remove the empty bucket

