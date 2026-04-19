package Statisticservices

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/dashboard"
	"github.com/walugembeabdulkareem/hospital/internal/repository/MyDashboardRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
)

type DashBoardSInterface interface {
	ShowAllStatistics(userId uint) (dashboard.TotalDashBoardResponseDto, error)
}
type DashBoardService struct {
	repo    MyDashboardRepository.DashBoardRInterface
	useRepo user.UserRInterface
}

func NewDasBoardSConstructor(repo MyDashboardRepository.DashBoardRInterface,
	useRepo user.UserRInterface) DashBoardSInterface {
	return &DashBoardService{
		repo:    repo,
		useRepo: useRepo,
	}
}

func (s *DashBoardService) ShowAllStatistics(userId uint) (dashboard.TotalDashBoardResponseDto, error) {
	//validate user login
	user, err := s.useRepo.FindUserByID(userId)
	if err != nil {
		return dashboard.TotalDashBoardResponseDto{}, err
	}
	return s.repo.GetAllDashboardStats(user)
}
