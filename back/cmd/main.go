package main

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/walugembeabdulkareem/hospital/cmd/app"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/DashBoardControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/OurServicesControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/authcontrollers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/labControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/patientControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/productControllers"
	"github.com/walugembeabdulkareem/hospital/internal/database"
	"github.com/walugembeabdulkareem/hospital/internal/repository/LabRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/MyDashboardRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/MypatientRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/myDepartmentsRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/productRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/services/Statisticservices"
	"github.com/walugembeabdulkareem/hospital/internal/services/departmentServices"
	"github.com/walugembeabdulkareem/hospital/internal/services/labServices"
	"github.com/walugembeabdulkareem/hospital/internal/services/patientServices"
	"github.com/walugembeabdulkareem/hospital/internal/services/productServices"
	userservices "github.com/walugembeabdulkareem/hospital/internal/services/userServices"
)

func main() {
	//load env files
	err := godotenv.Load()
	if err != nil {
		fmt.Println("failed to load the config files")
		return
	}
	//connect db
	MyDb, err := database.ConnectDb()
	if err != nil {
		return
	}
	//autoMigrate tables
	if err := database.CreateMigrations(MyDb); err != nil {
		return
	}
	//initialize layers
	//repositories
	useRepo := user.NewUserRConstructor(MyDb)
	roleRepo := user.NewRoleRConstructor(MyDb)
	departmentRepo := user.NewDepartmentRConstructor(MyDb)
	patientRepo := MypatientRepository.NewPatientRConstructor(MyDb)
	visitRepo := MypatientRepository.NewPatientVisitRConstructor(MyDb)
	consultationRepo := myDepartmentsRepository.NewConsultationRConstructor(MyDb)
	prescriptionRepo := myDepartmentsRepository.NewPrescriptionRConstructor(MyDb)
	productRepo := productRepository.NewProductRConstructor(MyDb)
	catRepo := productRepository.NewCategoryRConstructor(MyDb)
	requestRepo := LabRepository.NewLabRequestRConstructor(MyDb)
	dashBoardRepo := MyDashboardRepository.NewDashBoardRepository(MyDb)
	//services
	userService := userservices.NewUserSConstructor(useRepo, roleRepo, departmentRepo)
	roleService := userservices.NewRoleSConstructor(roleRepo, useRepo)
	departmentService := userservices.NewDepartmentSConstructor(departmentRepo, useRepo)
	patientService := patientServices.NewPatientSConstructor(patientRepo, useRepo, departmentRepo)
	visitService := patientServices.NewPatientVisitSConstructor(visitRepo, useRepo, patientRepo)
	consultationService := departmentServices.NewConsultationSConstructor(consultationRepo, useRepo, visitRepo)
	prescriptionService := departmentServices.NewPrescriptionSConstructor(prescriptionRepo, useRepo, consultationRepo, productRepo)
	catService := productServices.NewCategorySConstructor(catRepo, useRepo)
	pdtService := productServices.NewProductSConstructor(productRepo, useRepo, catRepo)
	requestService := labServices.NewLabRequestSConstructor(requestRepo, useRepo, consultationRepo)
	dashBoardS := Statisticservices.NewDasBoardSConstructor(dashBoardRepo, useRepo)
	//controllers
	myUserControllers := authcontrollers.NewUserCConstructor(userService)
	roleControllers := authcontrollers.NewRoleCConstructor(roleService)
	departmentControllers := authcontrollers.NewDepartmentCConstructor(departmentService)
	myPatientControllers := patientControllers.NewPatientCConstructor(patientService)
	visitControllers := patientControllers.NewPatientVisitCConstructor(visitService)
	consultationController := OurServicesControllers.NewConsultationCConstructor(consultationService)
	PrescriptionController := OurServicesControllers.NewPrescriptionCConstructor(prescriptionService)
	pdtController := productControllers.NewProductCConstructor(pdtService)
	CatController := productControllers.NewCategoryCConstructor(catService)
	labRequestController := labControllers.NewLabRequesCConstructor(requestService)
	dashC := DashBoardControllers.NewDashBoardController(dashBoardS)
	//create the app
	app := app.Application{
		AuthHandlers:         myUserControllers,
		RoleHandlers:         roleControllers,
		DepartmentHandlers:   departmentControllers,
		PatientHandlers:      myPatientControllers,
		VisitHandlers:        visitControllers,
		ConsultationHandlers: consultationController,
		PrescriptionHandlers: PrescriptionController,
		CategoryHandlers:     CatController,
		ProductHandlers:      pdtController,
		LabRequestHandlers:   labRequestController,
		DasHBoardHandlers:    dashC,
	}

	//mount the app
	app.Mount()

	//run the app
	if err := app.Run(); err != nil {
		fmt.Println("Failed to start server")
		return
	}

}
