# [Suite 000001] 測試 CKS RESTful User API 行為
## Requirements

1. Config `resource.cks.user_token` : sit user PAAT token
2. Config `resource.cks.project_id` : sit project ID
3. Config `openstack.project_name` : openstack 專案名稱
4. Config `openstack.network_name` : openstack network 名稱
5. Config `openstack.network_id` : openstack network id
6. Config `openstack.subnet_name` : : openstack subnet 名稱
7. Config `openstack.subnet_id` : openstack subnet id
8. Config `openstack.security_group_ids` : openstack security group id
9. Config `openstack.master_flavor_id` : openstack master flavor id
10. Config `openstack.worker_flavor_id` : openstack worker flavor id

## Description

主要測試 CKS RESTful User API 的行為。

## Steps

1. [pre-step] 拿測試使用者的 Token 作為後續呼叫 APIs 使用。
2. [SIT-01] 呼叫 Create Cluster API 且帶入 User Token，預期收到 `cluster_status` 為 `CREATING`。
3. [SIT-02] 呼叫 Get Cluster API 且帶入 User Token，預期收到 `cluster_status` 為 `CREATING`。
4. [SIT-03] 呼叫 List Clusters API 且帶入 User Token，預期結果沒有錯誤且回應內容符合預期。
5. [SIT-04] 確認建立 cluster 是否成功，執行 for loop 呼叫 Get Cluster API，直到回傳的 `cluster_status` 為 `READY` (等待時間為一小時)。
6. [SIT-05] 呼叫 Create Nodegroup API 且帶入 User Token，預期收到 `status` 為 `CREATING`。
7. [SIT-06] 確認建立 nodegroup 是否成功，執行 for loop 呼叫 Get Nodegroup API，直到回傳的 `status` 為 `READY` (等待時間為一小時)。
8. [SIT-07] 呼叫 List Nodegroups API 且帶入 User Token，預期結果沒有錯誤且回應內容符合預期。
9. [SIT-08] 呼叫 Update Nodegroup API 且帶入 User Token，預期收到 `status` 為 `UPDATING`。
10. [SIT-09] 確認更新 nodegroup 是否成功，執行 for loop 呼叫 Get Nodegroup API，直到回傳的 `status` 為 `READY` (等待時間為一小時)。
11. [SIT-10] 呼叫 Delete Nodegroup API 且帶入 User Token，預期收到 `status` 為 `DELETING`。
12. [SIT-11] 確認刪除 nodegroup 是否成功，執行 for loop 呼叫 Get Nodegroup API，直到回傳的 `status` 為 `DELETE_COMPLETE` (等待時間為一小時)。
13. [SIT-12] 呼叫 Download Kubeconfig API 且帶入 User Token，預期呼叫 Get Cluster 的 `isKubeconfigDownload` 為 `true`。
14. [SIT-13] 呼叫 Upgrade Cluster API 且帶入 User Token，預期收到 `cluster_status` 為 `UPDATING`。
15. [SIT-14] 確認 cluster 是否更新成功，執行 for loop 呼叫 Get Cluster API，直到回傳的 `cluster_status` 為 `READY` (等待時間為一小時)。
16. [SIT-15] 呼叫 Delete Cluster API 且帶入 User Token，預期收到 `cluster_status` 為 `DELETING`。
17. [SIT-16] 確認刪除 cluster 是否成功，執行 for loop 呼叫 Get Cluster API，直到回傳的 `status` 為 `DELETE_COMPLETE` (等待時間為10分鐘)。