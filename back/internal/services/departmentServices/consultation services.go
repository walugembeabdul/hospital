package departmentServices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"github.com/walugembeabdulkareem/hospital/internal/repository/MypatientRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/myDepartmentsRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/mapping"
)

type ConsultationSInterface interface {
	AddNewConsultation(userID uint, visitID uint, input departmentDto.CreateConsultationDto) error
	GetAllConsultations(userID uint) ([]departmentDto.ConsultationResponseDto, error)
	GetConsultationDetails(userID uint, requestedID uint) (departmentDto.ConsultationResponseDto, error)
}
type ConsultationService struct {
	repo             myDepartmentsRepository.ConsultationRInterface
	userRepo         user.UserRInterface
	patientVisitRepo MypatientRepository.PatientVisitRInterface
}

// constructor
func NewConsultationSConstructor(repo myDepartmentsRepository.ConsultationRInterface,
	userRepo user.UserRInterface, patientVisitRepo MypatientRepository.PatientVisitRInterface) ConsultationSInterface {
	return &ConsultationService{
		userRepo:         userRepo,
		repo:             repo,
		patientVisitRepo: patientVisitRepo,
	}
}
func (s *ConsultationService) AddNewConsultation(userID uint, visitID uint, input departmentDto.CreateConsultationDto) error {
	//get user id
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return fmt.Errorf("please login in to access this resource")
	}
	//get the patient visit id directly from url
	visit, err := s.patientVisitRepo.FindPatientVisitById(visitID)
	if err != nil {
		return fmt.Errorf("empty or invalid requested visit id")
	}
	//check logged in user can create the consultation
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreatePatientConsultation) {
		return fmt.Errorf("hello user with role(%s),you can't perform this action", user.Role.Name)
	}
	//allow the doctor to create any patient's in his department is consultation but the pharmacist only to the patient they created the visit for
	if user.Role.Name == string(tittles.DoctorRole) {
		if visit.Patient.DepartmentId != user.DepartmentID {
			return fmt.Errorf("hello user (%s) with role(%s),you can add consultation to the client you registered in your department", user.Name, user.Role.Name)
		}

	}

	//map dto to model
	response := departments.Consultation{
		Name:     input.Name,
		DoctorID: userID,
		VisitID:  visitID,
		Notes:    input.Notes,
	}
	//call the repository to add to db
	return s.repo.CreateNewConsultation(response)

}
func (s *ConsultationService) GetAllConsultations(userID uint) ([]departmentDto.ConsultationResponseDto, error) {
	//get a logged in user
	user, er := s.userRepo.FindUserByID(userID)
	if er != nil {
		return nil, er
	}
	//call the service
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewPatientConsultation) {
		return nil, fmt.Errorf("hello user with role(%s),you can't perform this action", user.Role.Name)

	}
	if user.Role.Name == string(tittles.DoctorRole) {
		response, err := s.repo.FindAllConsultationsByDoctorID(user.ID)
		if err != nil {
			return nil, err
		}
		return mapping.MapConsultationResponseDto(response), nil
	} else {
		response, err := s.repo.FindAllConsultationInDoctorDepartment(user.DepartmentID)
		if err != nil {
			return nil, err
		}
		return mapping.MapConsultationResponseDto(response), nil
	}
}
func (s *ConsultationService) GetConsultationDetails(userID uint, requestedID uint) (departmentDto.ConsultationResponseDto, error) {
	user, er := s.userRepo.FindUserByID(userID)
	if er != nil {
		return departmentDto.ConsultationResponseDto{}, er
	}
	//get requested consultation details
	consultation, err := s.repo.FindConsultationById(requestedID)
	if err != nil {
		return departmentDto.ConsultationResponseDto{}, fmt.Errorf("unable to find consultation with id %d", requestedID)
	}
	if !check.HasPermission(user.Role.Name, roleCheckDto.ViewPatientConsultation) {
		return departmentDto.ConsultationResponseDto{}, fmt.Errorf("hello user %s with role %s you can't access this role", user.Name, user.Role.Name)
	}
	if user.Role.Name == string(tittles.DoctorRole) {
		if consultation.PatientVisit.Patient.DepartmentId != user.DepartmentID {
			return departmentDto.ConsultationResponseDto{}, fmt.Errorf("hello you can't access a user outside your department")
		}
	}
	//map dto to model
	respose := departmentDto.ConsultationResponseDto{
		Name:         consultation.Name,
		Notes:        consultation.Notes,
		Doctor:       consultation.Doctor.Name,
		PatientVisit: consultation.PatientVisit.Patient.Name,
		ID:           consultation.ID,
	}
	return respose, nil
}
