package departmentServices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"github.com/walugembeabdulkareem/hospital/internal/repository/myDepartmentsRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/productRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/mapping"
)

type PrescriptionSInterface interface {
	AddNewPrescription(userID, consultationID uint, input departmentDto.CreatePrescriptionDto) error
	GetAllPrescriptions(userID uint) ([]departmentDto.PrescriptionResponseDto, error)
	GetPrescriptionDetails(userId, prescriptionId uint) (departmentDto.PrescriptionResponseDto, error)
}

type PrescriptionService struct {
	repo             myDepartmentsRepository.PrescriptionRInterface
	userRepo         user.UserRInterface
	consultationRepo myDepartmentsRepository.ConsultationRInterface
	productRepo      productRepository.ProductRInterface
}

// constructor
func NewPrescriptionSConstructor(repo myDepartmentsRepository.PrescriptionRInterface,
	userRepo user.UserRInterface,
	consultationRepo myDepartmentsRepository.ConsultationRInterface,
	productRepo productRepository.ProductRInterface) PrescriptionSInterface {
	return &PrescriptionService{
		repo:             repo,
		userRepo:         userRepo,
		consultationRepo: consultationRepo,
		productRepo:      productRepo,
	}
}

// create a prescription
func (s *PrescriptionService) AddNewPrescription(userID, consultationID uint, input departmentDto.CreatePrescriptionDto) error {
	//get a user(doctor) id to create the prescription
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return fmt.Errorf("you must be logged in")
	}
	//check who is allowed to create a prescription. I will use create consultation because he is the same title
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreatePatientConsultation) {
		return fmt.Errorf("hello user:%s with role: %d ,you can't perform this action", user.Name, user.Role.ID)
	}
	//get the consultation for adding on a prescription
	consultation, err := s.consultationRepo.FindConsultationById(consultationID)

	if err != nil {
		return fmt.Errorf("the requested patient consultation id does not exist(%d)", consultationID)
	}
	//allow only the doctor to create a prescription on the client the attended to in the consultation though later they can prescribe for any patient
	if user.Role.Name == string(tittles.DoctorRole) {
		if consultation.DoctorID != user.ID {
			return fmt.Errorf("you can't prescribe medicines to the patient you don't know about their condition")
		}
	}

	//validate status
	if !check.IsValidPrescriptionStatus(input.Status) {
		return fmt.Errorf("invalid prescription status format: %s ", input.Status)
	}
	//check if the consultation already has a prescription to avoid duplicate prescriptions
	existing, _ := s.repo.FindPrescriptionByConsultationID(consultation.ID)
	if existing.ID != 0 {
		return fmt.Errorf("prescription already exists for this consultation")
	}
	///validate items if they exist
	if len(input.Items) == 0 {
		return fmt.Errorf("prescription must at least have an item")
	}
	///map dto to model
	newPrescription := &departments.Prescription{
		ConsultationID: consultation.ID,
		Diagnosis:      input.Diagnosis,
		Notes:          input.Notes,
		History:        input.History,
		Status:         string(statuses.IsPendingPrescription),
	}
	//map the items
	for _, item := range input.Items {
		//validate product exists using item.productid
		_, err := s.productRepo.FindProductByID(item.ProductId)
		if err != nil {
			return fmt.Errorf("invalid or products selected")
		}
		newPrescription.Items = append(newPrescription.Items, departments.PrescriptionItem{
			Dosage:    item.Dosage,
			ProductID: item.ProductId,
			Quantity:  item.Quantity,
		})
	}
	//finally the repository to save to db
	return s.repo.CreateNewPrescription(newPrescription)
}

// get all products
func (s *PrescriptionService) GetAllPrescriptions(userID uint) ([]departmentDto.PrescriptionResponseDto, error) {
	//validate user login
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("you must be logged in")
	}
	//check who can see a prescription
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewPrescriptions) {
		return nil, fmt.Errorf("hello user:%s with role: %s ,you can't perform this action", user.Name, user.Role.Name)
	}
	//restrict which user can see what
	switch user.Role.Name {
	case string(tittles.DoctorRole):
		response, err := s.repo.FindAllPrescriptionsByDoctorId(user.ID)
		if err != nil {
			return nil, fmt.Errorf("there are no prescriptions by this doctor:%s", user.Name)
		}
		result := make([]departmentDto.PrescriptionResponseDto, 0)
		for _, p := range response {
			result = append(result, mapping.MapPrescriptionResponse(p))
		}
		return result, nil
	case string(tittles.SuperAdminRole):
		response, err := s.repo.FindAllPrescriptions()
		if err != nil {
			return nil, err
		}
		result := make([]departmentDto.PrescriptionResponseDto, 0)
		for _, p := range response {
			result = append(result, mapping.MapPrescriptionResponse(p))
		}
		return result, nil
	default:
		response, err := s.repo.FindAllPrescriptionsInDepartmentID(user.DepartmentID)
		if err != nil {
			return nil, err
		}
		result := make([]departmentDto.PrescriptionResponseDto, 0)
		for _, p := range response {
			result = append(result, mapping.MapPrescriptionResponse(p))
		}
		return result, nil
	}
}
func (s *PrescriptionService) GetPrescriptionDetails(userId, prescriptionId uint) (departmentDto.PrescriptionResponseDto, error) {
	//validate logged in user
	user, err := s.userRepo.FindUserByID(userId)
	if err != nil {
		return departmentDto.PrescriptionResponseDto{}, fmt.Errorf("you must be logged in")
	}
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewPrescriptions) {
		return departmentDto.PrescriptionResponseDto{}, fmt.Errorf("you not authorised to view this resource")
	}
	//get the requested prescription
	prescription, err := s.repo.FindAPrescription(prescriptionId)
	if err != nil {
		return departmentDto.PrescriptionResponseDto{}, fmt.Errorf("empty prescription details requested %d", prescriptionId)
	}
	if user.Role.Name != string(tittles.SuperAdminRole) {
		if prescription.Consultation.PatientVisit.Patient.DepartmentId != user.DepartmentID {
			return departmentDto.PrescriptionResponseDto{}, fmt.Errorf("access denied")
		}
	}
	//map dto to model
	return mapping.MapPrescriptionResponse(prescription), nil
}
