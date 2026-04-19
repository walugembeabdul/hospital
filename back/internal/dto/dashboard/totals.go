package dashboard

type TotalDashBoardResponseDto struct {
	TotalPatients               int64 `json:"total_patients"`
	TotalPrescriptions          int64 `json:"total_prescriptions"`
	TotalDepartments            int64 `json:"total_departments"`
	TotalUsers                  int64 `json:"total_users"`
	TotalPendingPrescriptions   int64 `json:"total_pending_prescriptions"`
	TotalCompletedPrescriptions int64 `json:"total_completed_prescriptions"`
	TotalDoctors                int64 `json:"total_doctors"`
	TotalPatientVisits          int64 `json:"total_patient_visits"`
	TotalTodayVisits            int64 `json:"total_todays_visits"`
	TotalConsultations          int64 `json:"total_consultations"`
	TodayConsultations          int64 `json:"today_consultations"`
	PendingLabResults           int64 `json:"pending_lab_results"`
}
