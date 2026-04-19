package statuses

type PrescriptionStatus string

var (
	ISCompletedPrescription  PrescriptionStatus = "Completed"
	IsPendingPrescription    PrescriptionStatus = "pending"
	IsProcessingPrescription PrescriptionStatus = "processing"
	IsCancelledPrescription  PrescriptionStatus = "cancelled"
)
