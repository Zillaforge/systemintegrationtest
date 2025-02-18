# [Suite 00002] Create/Delete Bucket and Upload/Delete Object

## Requirements
1. Config `resource.des.Host` : des server address
2. Config `resource.des.region` : region
3. Config `resource.des.access` : user access key
4. Config `resource.des.secret` : user secret key


## Description
測試 data exchange storage 在 cloud storage 上的檔案傳輸功能


## Steps
1. [SIT-01] Call `ListBucket` API to list all buckets in S3
