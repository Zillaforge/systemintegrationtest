# [Suite 00001] List Projects

## Requirements
1. Config `resource.crm.host` : crm server address
2. Config `resource.crm.project` : project ID
3. Config `resource.crm.user_token` : User token


## Description
測試 `Get /crm/api/v1/project/{project-id}/repositories` API


## Steps

1. [SIT-01] Call `listProjectRepositories` api with valid parameters, expect success response(200) & has several specified keys in response body.
