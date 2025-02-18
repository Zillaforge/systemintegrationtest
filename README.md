# System Integration Test (PegaSIT)

Pegasus系列服務專用的系統整合測試工具，每個服務(源, Resource)都有專屬的測試項目(Suite)。

## Basic Commands

- 列出有多少資源(Resource)

```=sh
go run main.go -c etc/system-integration-test.yaml list resources

>>> All support resource for SIT:
>>>         [iam]
```

- 列出資源下的測試項目(Suite)

```=sh
go run main.go -c etc/system-integration-test.yaml list suites --resource iam

>>> # [Suite 000001] 管理員登入測試 (iam/Suite000001)
>>> # [Suite 000002] 管理員身份驗證使用者RESTful APIs (iam/Suite000002)
>>> # [Suite 000003] 管理員身份驗證使用者RESTful APIs錯誤情境 (iam/Suite000003)
```

- 執行單ㄧ資源的一個以上測試
  
  多個測試使用逗號隔開(comma)

```=sh
go run main.go -c etc/system-integration-test.yaml sit single --resource iam --suites Suite000003

>>> >>> Start iam/Suite000003 : # [Suite 000003] 管理員身份驗證使用者RESTful APIs錯誤情境
>>>         ===> PASS       SIT01EmptyBody  (elapsed: 15.00ms)
>>>         ===> PASS       SIT02UnFieldAccount     (elapsed: 18.00ms)
>>>         ===> PASS       SIT03UnFieldPassword    (elapsed: 11.00ms)
>>>         ===> PASS       SIT04UnFieldDisplayName (elapsed: 19.00ms)
>>>         ===> PASS       SIT05EmailFormatInvalidation    (elapsed: 28.00ms)
>>>         ===> PASS       SIT06ExtraFormatInvalidation    (elapsed: 16.00ms)
>>> >>> Summary iam/Suite000003 PASS
```

- 執行單ㄧ資源的一個以上測試且執行特定SIT
  
  多個測試使用逗號隔開(comma)

```=sh
go run main.go -c etc/system-integration-test.yaml sit single --resource iam --suites Suite000003 --regexp ^SIT03

>>> >>> Start iam/Suite000003 : # [Suite 000003] 管理員身份驗證使用者RESTful APIs錯誤情境
>>>         ===> SKIP       SIT01EmptyBody  (elapsed: 15.00ms)
>>>         ===> SKIP       SIT02UnFieldAccount     (elapsed: 18.00ms)
>>>         ===> PASS       SIT03UnFieldPassword    (elapsed: 11.00ms)
>>>         ===> SKIP       SIT04UnFieldDisplayName (elapsed: 19.00ms)
>>>         ===> SKIP       SIT05EmailFormatInvalidation    (elapsed: 28.00ms)
>>>         ===> SKIP       SIT06ExtraFormatInvalidation    (elapsed: 16.00ms)
>>> >>> Summary iam/Suite000003 PASS
```

- 執行全部測試

```=sh
go run main.go -c etc/system-integration-test.yaml sit run --all

>>> >>> Start iam/Suite000001 : # [Suite 000001] 管理員登入測試
>>>         ===> PASS       SIT00AdminLogin (elapsed: 18.00ms)
>>> >>> Summary iam/Suite000001 PASS
>>> 
>>> >>> Start iam/Suite000002 : # [Suite 000002] 管理員身份驗證使用者RESTful APIs
>>>         ===> PASS       SIT01CreateUser (elapsed: 62.00ms)
>>>         ===> PASS       SIT02GetUser    (elapsed: 32.00ms)
>>>         ===> PASS       SIT03LoginUser  (elapsed: 10.00ms)
>>>         ===> PASS       SIT04ChangePassword     (elapsed: 20.00ms)
>>>         ===> PASS       SIT05AfterChangePasswordLoginUser       (elapsed: 8.00ms)
>>>         ===> PASS       SIT99DeleteUser (elapsed: 19.00ms)
>>> >>> Summary iam/Suite000002 PASS
>>> 
>>> >>> Start iam/Suite000003 : # [Suite 000003] 管理員身份驗證使用者RESTful APIs錯誤情境
>>>         ===> PASS       SIT01EmptyBody  (elapsed: 16.00ms)
>>>         ===> PASS       SIT02UnFieldAccount     (elapsed: 19.00ms)
>>>         ===> PASS       SIT03UnFieldPassword    (elapsed: 15.00ms)
>>>         ===> PASS       SIT04UnFieldDisplayName (elapsed: 17.00ms)
>>>         ===> PASS       SIT05EmailFormatInvalidation    (elapsed: 22.00ms)
>>>         ===> PASS       SIT06ExtraFormatInvalidation    (elapsed: 12.00ms)
>>> >>> Summary iam/Suite000003 PASS
```

- 執行單一資源的全部測試

```=sh
go run main.go -c etc/system-integration-test.yaml sit run --all --resource iam

>>> >>> Start iam/Suite000001 : # [Suite 000001] 管理員登入測試
>>>         ===> PASS       SIT00AdminLogin (elapsed: 18.00ms)
>>> >>> Summary iam/Suite000001 PASS
>>> 
>>> >>> Start iam/Suite000002 : # [Suite 000002] 管理員身份驗證使用者RESTful APIs
>>>         ===> PASS       SIT01CreateUser (elapsed: 62.00ms)
>>>         ===> PASS       SIT02GetUser    (elapsed: 32.00ms)
>>>         ===> PASS       SIT03LoginUser  (elapsed: 10.00ms)
>>>         ===> PASS       SIT04ChangePassword     (elapsed: 20.00ms)
>>>         ===> PASS       SIT05AfterChangePasswordLoginUser       (elapsed: 8.00ms)
>>>         ===> PASS       SIT99DeleteUser (elapsed: 19.00ms)
...
```

## Create New Resource or Suite

- 製作新的資源(Resource)
  
```=sh
go run main.go -c etc/system-integration-test.yaml make resource --resource cs

>>> Created new package folders resources/cs on cs
>>> Added imports package systemintegrationtest/resources/cs on resources
>>> Added imports package systemintegrationtest/resources/iam on resources
```

- 重新製作資源Package檔案

  主要會重新掃描 `resources`下所有的 package名稱，並且製作新的 `resources.go`

```=sh
go run main.go -c etc/system-integration-test.yaml make resource 

>>> Added imports package systemintegrationtest/resources/cs on resources
>>> Added imports package systemintegrationtest/resources/iam on resources
```

- 重新製作測試項目(Suite)

```=sh
go run main.go -c etc/system-integration-test.yaml make suite --resource iam

>>> Added imports package systemintegrationtest/resources/iam/suite000001 on iam
>>> Added imports package systemintegrationtest/resources/iam/suite000002 on iam
>>> Added imports package systemintegrationtest/resources/iam/suite000003 on iam
```

- 製作新的測試項目(Suite)

```=sh
go run main.go -c etc/system-integration-test.yaml make suite --resource iam --num 4

>>> Created new package folders resources/iam/suite000004 on iam
>>> Created new suite resources/iam/suite000004/core.go on iam
>>> Created new suite resources/iam/suite000004/README.md on iam
>>> Added imports package systemintegrationtest/resources/iam/suite000001 on iam
>>> Added imports package systemintegrationtest/resources/iam/suite000002 on iam
>>> Added imports package systemintegrationtest/resources/iam/suite000003 on iam
>>> Added imports package systemintegrationtest/resources/iam/suite000004 on iam
```

## 參數說明

### Suite層級的參數

- FallThrough: 預設值為false，表示當Suite中的任一個SIT發生錯誤時，是否需要繼續執行後面的SIT。

    > 當Suite設定為FallThrough模式時，須在Suite READMD註記使用FallThrough行為
