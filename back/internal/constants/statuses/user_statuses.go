package statuses

type UserStatuses string

var (
	ActiveUser     UserStatuses = "active"
	SuspendedUser  UserStatuses = "suspended"
	TerminatedUser UserStatuses = "terminated"
)
