package main

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/walugembeabdulkareem/hospital/cmd/app"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/authcontrollers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/patientControllers"
	"github.com/walugembeabdulkareem/hospital/internal/database"
	"github.com/walugembeabdulkareem/hospital/internal/repository/MypatientRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/services/patientServices"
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
	//services
	userService := userservices.NewUserSConstructor(useRepo, roleRepo, departmentRepo)
	roleService := userservices.NewRoleSConstructor(roleRepo, useRepo)
	departmentService := userservices.NewDepartmentSConstructor(departmentRepo, useRepo)
	patientService := patientServices.NewPatientSConstructor(patientRepo, useRepo, departmentRepo)
	//controllers
	myUserControllers := authcontrollers.NewUserCConstructor(userService)
	roleControllers := authcontrollers.NewRoleCConstructor(roleService)
	departmentControllers := authcontrollers.NewDepartmentCConstructor(departmentService)
	myPatientControllers := patientControllers.NewPatientCConstructor(patientService)
	//create the app
	app := app.Application{
		AuthHandlers:       myUserControllers,
		RoleHandlers:       roleControllers,
		DepartmentHandlers: departmentControllers,
		PatientHandlers:    myPatientControllers,
	}

	//mount the app
	app.Mount()

	//run the app
	if err := app.Run(); err != nil {
		fmt.Println("Failed to start server")
		return
	}

}
