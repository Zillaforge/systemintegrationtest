package constants

const (
	// cluster status / nodegroup status
	CksReady          = "READY"
	CksCreating       = "CREATING"
	CksCreateFailed   = "CREATE_FAILED"
	CksUpdating       = "UPDATING"
	CksUpdateFailed   = "UPDATE_FAILED"
	CksDeleting       = "DELETING"
	CksDeleteComplete = "DELETE_COMPLETE"
	CksDeleteFailed   = "DELETE_FAILED"

	// 建立/更新/刪除 資源等待時間
	CreateActionWaitTimeInMinutes = 60
	UpdateActionWaitTimeInMinutes = 60
	DeleteActionWaitTimeInMinutes = 15
)
