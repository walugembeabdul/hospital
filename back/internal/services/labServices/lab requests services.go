package labServices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/labDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"github.com/walugembeabdulkareem/hospital/internal/repository/LabRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/myDepartmentsRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/mapping"
)

type LabRequestSInterface interface {
	AddNewLabRequest(userID, consultationId uint, input labDto.CreateLabRequestDto) error
	GetAllLabRequests(userID uint) ([]labDto.LabRequestResponse, error)
	GetLabRequestDetails(userID, requestId uint) (labDto.LabRequestResponse, error)
}
type LabRequestService struct {
	repo             LabRepository.LabRequestRInterface
	userRepo         user.UserRInterface
	consultationRepo myDepartmentsRepository.ConsultationRInterface
}

func NewLabRequestSConstructor(repo LabRepository.LabRequestRInterface, userRepo user.UserRInterface,
	consultationRepo myDepartmentsRepository.ConsultationRInterface) LabRequestSInterface {
	return &LabRequestService{
		repo:             repo,
		userRepo:         userRepo,
		consultationRepo: consultationRepo,
	}
}
func (s *LabRequestService) AddNewLabRequest(userID, consultationId uint, input labDto.CreateLabRequestDto) error {
	//validate user logins
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return err
	}
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreateLabRequestAllowedRoles) {
		return fmt.Errorf("hello user:%s with role:%s you can't perform this action", user.Name, user.Role.Name)
	}
	//get patient visit
	consultation, err := s.consultationRepo.FindConsultationById(consultationId)
	if err != nil {
		return err
	}
	//authorise super_admin to request any ones lab request
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
	//any patient
	case string(tittles.AdminRole):
		if consultation.ID != 0 && consultation.VisitID != 0 {
			if consultation.PatientVisit.Patient.DepartmentId != user.DepartmentID {
				return fmt.Errorf("hello admin:%s you can only attend to clients with you department", user.Name)
			}
		}

	case string(tittles.DoctorRole):
		if consultation.DoctorID != user.ID {
			return fmt.Errorf("hello you can't attend to a patient you never registered")
		}
	default:
		return fmt.Errorf("you are not allowed to perform this action")

	}
	//map dto to model
	response := departments.LabRequest{

		Name:           input.Name,
		Status:         string(statuses.PendingRequest),
		Date:           input.Date,
		VisitID:        consultation.VisitID,
		ConsultationID: consultationId,
	}
	return s.repo.CreateNewLabRequest(response)
}
func (s *LabRequestService) GetAllLabRequests(userID uint) ([]labDto.LabRequestResponse, error) {
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return nil, err

	}
	var request []departments.LabRequest
	var er error
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
		///super_admin should see all requests
		request, er = s.repo.GetAllLabRequests()
	case string(tittles.AdminRole):
		request, err = s.repo.FindAllRequestsInDepartment(user.DepartmentID)
	//admin all departmental requests
	case string(tittles.DoctorRole):
		request, er = s.repo.FindAllRequestsByDoctor(user.ID)
	//doctor only his request
	default:
		return nil, fmt.Errorf("you are not allowed to perform this action")
	}
	if er != nil {
		return nil, err
	}
	response := []labDto.LabRequestResponse{}

	for _, v := range request {
		response = append(response, mapping.LabRequestResponseDtoToModel(v))
	}
	return response, nil

}
func (s *LabRequestService) GetLabRequestDetails(userID, requestId uint) (labDto.LabRequestResponse, error) {
	//validate user login
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return labDto.LabRequestResponse{}, err
	}
	request, err := s.repo.FindLabRequestById(requestId)
	if err != nil {
		return labDto.LabRequestResponse{}, err
	}
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
	//allow all
	case string(tittles.AdminRole):
		if request.Consultation.PatientVisit.Patient.DepartmentId != user.DepartmentID {
			return labDto.LabRequestResponse{}, fmt.Errorf("you can't access requests outside you department")
		}
	default:
		if request.Consultation.DoctorID != user.ID {
			return labDto.LabRequestResponse{}, err
		}
	}
	return mapping.LabRequestResponseDtoToModel(request), nil
}
