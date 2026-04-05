package check

import "github.com/walugembeabdulkareem/hospital/internal/constants/statuses"

func IsValidUserStatus(status statuses.UserStatuses) bool {
	switch status {
	case statuses.ActiveUser, statuses.TerminatedUser, statuses.SuspendedUser:
		return true
	default:
		return false
	}

}
