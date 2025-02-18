# [Suite 00002] List Private networks

## Requirements
1. Config `resource.rss.host` : rss server address
2. Config `resource.rss.project` : project ID
3. Config `resource.rss.user_token` : User token


## Description
測試 `GET /project/{project-id}/private_networks` API


## Steps
1. [SIT-01] Call `get_private_networks` API