# [Suite 00001] List project Logs

## Requirements
1. Config `resource.ats.host` : ats server address
2. Config `resource.ats.project` : project ID
3. Config `resource.ats.user_token` : User token


## Description
測試 `列出專案Logs` API


## Steps

1. [SIT-01] Call `listProjectLogs` api with valid parameters, expect success response(200) & has "total" in response body.


