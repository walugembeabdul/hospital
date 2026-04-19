package check

import "github.com/walugembeabdulkareem/hospital/internal/constants/statuses"

func IsValidPrescriptionStatus(status statuses.PrescriptionStatus) bool {
	switch status {
	case statuses.IsCancelledPrescription, statuses.IsPendingPrescription, statuses.ISCompletedPrescription, statuses.IsProcessingPrescription:
		return true

	default:
		return false

	}
}
