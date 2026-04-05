package statuses

type PatientStatuses string

var (
	VipPatient      PatientStatuses = "vip"
	OrdinaryPatient PatientStatuses = "ordinary"
	StaffPatient    PatientStatuses = "staff"
)
