package statuses

type LabRequestStatuses string

var (
	PendingRequest    LabRequestStatuses = "pending"
	CompletedRequest  LabRequestStatuses = "completed"
	ProcessingRequest LabRequestStatuses = "processing"
	CancelledRequest  LabRequestStatuses = "cancelled"
)
