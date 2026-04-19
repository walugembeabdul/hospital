package patientServices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"github.com/walugembeabdulkareem/hospital/internal/repository/MypatientRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/mapping"
)

type PatientVisitsSInterface interface {
	AddNewPatientVisit(userID uint, input patientDto.CreatePatientVisitDto) error
	GetAllPatientVisit(userId uint) ([]patientDto.PatientVisitResponse, error)
	GetPatientVisitDetails(userId, requestedVisitId uint) (patientDto.PatientVisitResponse, error)
	GetAPatientWithVisitInfo(userId, patientId uint) ([]patientDto.PatientVisitResponse, error)
}
type PatientVisitsService struct {
	repo        MypatientRepository.PatientVisitRInterface
	userRepo    user.UserRInterface
	patientRepo MypatientRepository.PatientRInterface
}

// constructor
func NewPatientVisitSConstructor(repo MypatientRepository.PatientVisitRInterface,
	userRepo user.UserRInterface,
	patientRepo MypatientRepository.PatientRInterface) PatientVisitsSInterface {
	return &PatientVisitsService{
		repo:        repo,
		userRepo:    userRepo,
		patientRepo: patientRepo,
	}
}

func (s *PatientVisitsService) AddNewPatientVisit(userID uint, input patientDto.CreatePatientVisitDto) error {
	//get loged in user id to create the patient visit
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return fmt.Errorf("you need to have logged in to access this resource")
	}
	//get patient to be added in
	patient, err := s.patientRepo.FindPatientByID(input.PatientId)
	if err != nil {
		return fmt.Errorf("failed to retrieve patient details with this id")
	}
	///check if the logged in user has the rights to create the user
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreatePatientRoles) {
		return fmt.Errorf("you need to have permission to create a patient visit")
	}
	//restrict users to which patient each can create
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
		//allow him to create any user
	//if admin create user only to their departments
	case string(tittles.AdminRole):
		if user.DepartmentID != patient.DepartmentId {
			return fmt.Errorf("you can only add a patient visit to a patient in your department")
		}
	default:
		if user.ID != patient.CreatedBy {
			return fmt.Errorf("you can only add a patient visit to a patient you created in the system")
		}
	}
	//map dto to model
	response := auth.PatientVisit{
		Date:      input.Date,
		PatientID: input.PatientId,
		CreatedBy: userID,
	}
	return s.repo.CreateNewPatientVisit(response)
}
func (s *PatientVisitsService) GetAllPatientVisit(userId uint) ([]patientDto.PatientVisitResponse, error) {
	//get id for logged in user who wants to view patient visits
	user, err := s.userRepo.FindUserByID(userId)
	if err != nil {
		return nil, fmt.Errorf("you need to have logged in to access this resource")
	}
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewPatients) {
		return nil, fmt.Errorf("you need to have permission to view a patient visit")
	}
	//restrict what each user can see
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
		patients, err := s.repo.FindAllPatientsVisit()
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve patient visits details")
		}
		return mapping.MapPatientVisitToDto(patients), nil
	case string(tittles.AdminRole):
		patients, err := s.repo.FindAllPatientsByPatientDepartmentID(user.DepartmentID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve patient visits details because you don't belong to this department")
		}
		return mapping.MapPatientVisitToDto(patients), nil
	default:
		patients, err := s.repo.FindAllPatientVisitsByCreator(user.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve patient visits details")
		}
		return mapping.MapPatientVisitToDto(patients), nil

	}
}
func (s *PatientVisitsService) GetPatientVisitDetails(userId, requestedVisitId uint) (patientDto.PatientVisitResponse, error) {
	//get user id
	user, err := s.userRepo.FindUserByID(userId)
	if err != nil {
		return patientDto.PatientVisitResponse{}, err
	}

	///get target patient visit
	visit, err := s.repo.FindPatientVisitById(requestedVisitId)
	if err != nil {
		return patientDto.PatientVisitResponse{}, err
	}
	//check if user is allowed to see visits
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewSinglePatient) {
		return patientDto.PatientVisitResponse{}, fmt.Errorf("you cant access this resource")
	}
	//check who can see which visit details
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
	//can see all
	case string(tittles.AdminRole):
		if visit.Patient.DepartmentId != user.DepartmentID {
			return patientDto.PatientVisitResponse{}, fmt.Errorf("you can only see visit details in your department")
		}
	default:
		if visit.CreatedBy != user.ID {
			return patientDto.PatientVisitResponse{}, fmt.Errorf("you cant access this resource")
		}
	}
	response := patientDto.PatientVisitResponse{
		Creator: visit.Creator.Name,
		Date:    visit.Date,
		ID:      visit.ID,
	}
	return response, nil
}
func (s *PatientVisitsService) GetAPatientWithVisitInfo(userId, patientId uint) ([]patientDto.PatientVisitResponse, error) {
	//validate user logins
	user, err := s.userRepo.FindUserByID(userId)
	if err != nil {
		return []patientDto.PatientVisitResponse{}, err
	}
	//get the patient
	patient, err := s.patientRepo.FindPatientByID(patientId)
	if err != nil {
		return []patientDto.PatientVisitResponse{}, err
	}
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewSinglePatient) {
		return []patientDto.PatientVisitResponse{}, fmt.Errorf("you cant access this resource")
	}
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
	case string(tittles.AdminRole):
		if patient.DepartmentId != user.DepartmentID {
			return []patientDto.PatientVisitResponse{}, fmt.Errorf("you can only see visit details in your department")
		}
	default:
		if patient.CreatedBy != user.ID {
			return []patientDto.PatientVisitResponse{}, fmt.Errorf("you cant access this resource")
		}

	}
	//call the repository
	visit, err := s.repo.FindAllPatientsVisitsByPatientID(patientId)
	if err != nil {
		return []patientDto.PatientVisitResponse{}, err
	}
	return mapping.MapPatientVisitToDto(visit), nil
}
