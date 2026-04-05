package patientServices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	patientrepository "github.com/walugembeabdulkareem/hospital/internal/repository/MypatientRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/mapping"
)

type PatientSInterface interface {
	AddNewPatient(userID uint, input patientDto.CreatePatientDto) error
	GetAllPatients(userId uint) ([]patientDto.PatientResponse, error)
	GetAPatient(userID, patientID uint) (patientDto.PatientResponse, error)
}
type PatientService struct {
	repo           patientrepository.PatientRInterface
	userRepo       user.UserRInterface
	departmentRepo user.DepartmentRInterface
}

func NewPatientSConstructor(repo patientrepository.PatientRInterface,
	userRepo user.UserRInterface, departmentRepo user.DepartmentRInterface) PatientSInterface {
	return &PatientService{
		repo:           repo,
		userRepo:       userRepo,
		departmentRepo: departmentRepo,
	}
}
func (s *PatientService) AddNewPatient(userID uint, input patientDto.CreatePatientDto) error {
	///check who is creating the patient
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return fmt.Errorf("no access to this resource ..kindly login")
	}
	//check role restrictions
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreatePatientRoles) {
		return fmt.Errorf("you don't have the required permission")

	}
	//let other allowed roles assign patients only to their departments
	if user.Role.Name != string(tittles.SuperAdminRole) {

		if input.DepartmentId != user.DepartmentID {
			return fmt.Errorf("department id does not match.hence you cant assign users to a department you dont belong too")

		}
	}
	//check if provided statuses exists
	if !check.IsValidPatientStatus(input.Status) {
		return fmt.Errorf("invalid patient status")
	}
	//map dto to model
	patient := auth.Patient{
		Name:         input.Name,
		Email:        input.Email,
		Phone:        input.Phone,
		NextOfKin:    input.NextOfKin,
		Status:       string(input.Status),
		CreatedBy:    userID,
		DepartmentId: input.DepartmentId,
	}
	return s.repo.CreateNewPatient(patient)
}
func (s *PatientService) GetAllPatients(userId uint) ([]patientDto.PatientResponse, error) {
	user, err := s.userRepo.FindUserByID(userId)
	if err != nil {
		return nil, fmt.Errorf("no access to this resource ..kindly login")
	}
	//check if user is allowed to access the resource
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewPatients) {
		return nil, fmt.Errorf("you don't have the required permission")
	}
	//check what each allowed role can access
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
		patients, err := s.repo.FindAllPatients()
		if err != nil {
			return []patientDto.PatientResponse{}, err
		}
		return mapping.PatientResponseMap(patients), nil
	case string(tittles.AdminRole):
		patients, err := s.repo.FindPatientsByDepartmentId(user.DepartmentID)
		if err != nil {
			return []patientDto.PatientResponse{}, err
		}
		return mapping.PatientResponseMap(patients), nil

	default:
		patients, err := s.repo.FindAllPatientsByCreatorId(user.ID)
		if err != nil {
			return []patientDto.PatientResponse{}, err
		}
		return mapping.PatientResponseMap(patients), nil

	}
}
func (s *PatientService) GetAPatient(userID, patientID uint) (patientDto.PatientResponse, error) {
	//get user id
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return patientDto.PatientResponse{}, err
	}
	patient, err := s.repo.FindPatientByID(patientID)
	if err != nil {
		return patientDto.PatientResponse{}, err
	}
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewSinglePatient) {
		return patientDto.PatientResponse{}, fmt.Errorf("you don't have the required permission")
	}
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
	case string(tittles.AdminRole):
		if patient.DepartmentId != user.DepartmentID {
			return patientDto.PatientResponse{}, fmt.Errorf("only admins can see all the patients in the department")
		}
	default:
		if patient.CreatedBy != user.ID {
			return patientDto.PatientResponse{}, fmt.Errorf("you can only see details of a user you created")
		}
	}
	//map patient dto to model
	response := patientDto.PatientResponse{
		Name:       patient.Name,
		Email:      patient.Email,
		Phone:      patient.Phone,
		Status:     string(patient.Status),
		NextOfKin:  patient.NextOfKin,
		Creator:    patient.Creator.Name,
		Department: patient.Department.Name,
		ID:         patient.ID,
	}
	return response, nil
}
