package app

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/DashBoardControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/OurServicesControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/authcontrollers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/labControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/patientControllers"
	"github.com/walugembeabdulkareem/hospital/internal/controllers/productControllers"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/password/middleware"
)

type Application struct {
	Router               *gin.Engine
	AuthHandlers         authcontrollers.UserCInterface
	RoleHandlers         authcontrollers.RoleCInterface
	PatientHandlers      patientControllers.PatientCInterface
	DepartmentHandlers   authcontrollers.DepartmentCInterface
	VisitHandlers        patientControllers.PatientVisitCInterface
	ConsultationHandlers OurServicesControllers.ConsultationCInterface
	PrescriptionHandlers OurServicesControllers.PrescriptionCInterface
	CategoryHandlers     productControllers.CategoryCInterface
	ProductHandlers      productControllers.ProductCInterface
	LabRequestHandlers   labControllers.LabRequestCInterface
	DasHBoardHandlers    DashBoardControllers.DashBoardCInterface
	DB                   any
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
	//visits routes
	visit := api.Group("/visit")
	visit.Use(middleware.AuthMiddleware())
	{
		visit.POST("/create", app.VisitHandlers.NewPatientVisit)
		visit.GET("/index", app.VisitHandlers.AllVisits)
		visit.GET("/show/visit_details/:id/info", app.VisitHandlers.PatientAndVisitsInfo)
		visit.GET("/show/:id", app.VisitHandlers.VisitDetails)
	}
	//consultation api routes
	consultation := api.Group("/consultation")
	consultation.Use(middleware.AuthMiddleware())
	{
		consultation.POST("/create", app.ConsultationHandlers.NewConsultation)
		consultation.GET("/index", app.ConsultationHandlers.AllConsultations)
		consultation.GET("/show/:id", app.ConsultationHandlers.ConsultationDetails)
	}
	//prescription routes
	prescription := api.Group("/prescription")
	prescription.Use(middleware.AuthMiddleware())
	{
		prescription.POST("/create", app.PrescriptionHandlers.NewPrescription)
		prescription.GET("/index", app.PrescriptionHandlers.AllPrescriptions)
		prescription.GET("/show/:id", app.PrescriptionHandlers.PrescriptionDetails)
	}
	//end of prescription routes
	//category handlers
	category := api.Group("/category")
	category.Use(middleware.AuthMiddleware())
	{
		category.POST("/create", app.CategoryHandlers.NewCategory)
		category.GET("/index", app.CategoryHandlers.AllCategories)
		category.GET("/show/:id", app.CategoryHandlers.CategoryDetails)
	}
	//end of category routes
	//product routes

	product := api.Group("/product")
	product.Use(middleware.AuthMiddleware())
	{
		product.POST("/create", app.ProductHandlers.NewProduct)
		product.GET("/index", app.ProductHandlers.AllProducts)
		product.GET("/show/:id", app.ProductHandlers.ProductDetails)
		product.GET("/statuses", app.ProductHandlers.GetProductStatuses)
	}
	//end of product routes
	//lab request
	labRequest := api.Group("/lab_request")
	labRequest.Use(middleware.AuthMiddleware())
	{
		labRequest.GET("create", app.LabRequestHandlers.NewLabRequest)
		labRequest.GET("/index", app.LabRequestHandlers.AllLabRequests)
		labRequest.GET("/show/:id", app.LabRequestHandlers.LabRequestDetails)
	}
	dashboard := api.Group("dashboard")
	dashboard.Use(middleware.AuthMiddleware())
	{
		dashboard.GET("/index", app.DasHBoardHandlers.AllStats)
	}
	//end of lab request
	app.Router = r

}
func (app *Application) Run() error {
	return app.Router.Run(":3000")

}
