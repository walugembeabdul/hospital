package check

import "github.com/walugembeabdulkareem/hospital/internal/constants/statuses"

func IsValidPatientStatus(status statuses.PatientStatuses) bool {
	switch status {
	case statuses.VipPatient, statuses.OrdinaryPatient, statuses.StaffPatient:
		return true
	default:
		return false
	}
}
