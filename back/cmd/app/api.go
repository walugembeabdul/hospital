package app

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/authcontrollers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/patientControllers"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/password/middleware"
)

type Application struct {
	Router             *gin.Engine
	AuthHandlers       authcontrollers.UserCInterface
	RoleHandlers       authcontrollers.RoleCInterface
	PatientHandlers    patientControllers.PatientCInterface
	DepartmentHandlers authcontrollers.DepartmentCInterface
	DB                 any
}

func (app *Application) Mount() {
	//
	r := gin.Default()
	//allow cors
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // Vue dev server
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	//declare api routes
	api := r.Group("/api")
	//declare public api  routes
	//home route
	api.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"Message": "Welcome to our HomePage",
		})
	})

	//declare public register api
	api.POST("/create/user", app.AuthHandlers.RegisterUser)
	api.POST("/login/user", app.AuthHandlers.SignUpUser)
	api.GET("/index/statuses", app.AuthHandlers.GetUserStatus)

	//declare middleware routes
	users := api.Group("/user")

	users.Use(middleware.AuthMiddleware())
	{ //create a user
		users.POST("/admin/register", middleware.AllowedRoles(string(tittles.SuperAdminRole), string(tittles.AdminRole)), app.AuthHandlers.AdminRegisterUser)
		users.GET("/index/users", app.AuthHandlers.AllUsers)
		users.GET("/show/user/:id", app.AuthHandlers.SingleUser)
		departments := users.Group("/department")
		departments.POST("/create", middleware.AllowedRoles(string(tittles.SuperAdminRole)), app.DepartmentHandlers.NewDepartment)
		departments.GET("/index", app.DepartmentHandlers.AllDepartments)
		departments.GET("/show/:id", app.DepartmentHandlers.SingleDepartment)
	}
	roles := api.Group("/role")
	roles.Use(middleware.AuthMiddleware())
	{
		roles.POST("/create", middleware.AllowedRoles(string(tittles.SuperAdminRole)), app.RoleHandlers.NewRole)
		roles.GET("/show/:id", app.RoleHandlers.SingleRole)
		roles.GET("/index", app.RoleHandlers.MyRoles)

	}
	patients := api.Group("/patient")
	patients.Use(middleware.AuthMiddleware())
	{
		patients.POST("/create", middleware.AllowedRoles(string(tittles.SuperAdminRole), string(tittles.AdminRole), string(tittles.DispenserRole),
			string(tittles.PharmacistRole), string(tittles.DoctorRole)), app.PatientHandlers.CreateNewPatient)
		patients.GET("/show/:id", app.PatientHandlers.SinglePatient)
		patients.GET("/statuses", app.PatientHandlers.GetPatientStatuses)
		patients.GET("/index", app.PatientHandlers.AllPatients)

	}
	app.Router = r

}
func (app *Application) Run() error {
	return app.Router.Run(":3000")

}
