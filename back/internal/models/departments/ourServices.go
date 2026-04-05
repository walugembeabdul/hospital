package departments

import (
	"time"

	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type Consultation struct {
	gorm.Model
	Name         string
	VisitID      uint
	PatientVisit auth.PatientVisit `gorm:"foreignKey:VisitID"`
	Notes        string
	DepartMentID uint
	Department   auth.Department `gorm:"foreignKey:DepartMentID"`
	UserID       uint
	User         auth.User `gorm:"foreignKey:UserID"`
}
type Prescription struct {
	gorm.Model
	ConsultationID uint
	VisitID        uint

	Items []PrescriptionItem
}

type PrescriptionItem struct {
	gorm.Model
	PrescriptionID uint
	ProductID      uint
	Product        Product

	Quantity int
	Dosage   string
}
type Category struct {
	gorm.Model
	Name string `gorm:"not null;type:varchar(100);uniqueIndex"`
}
type Product struct {
	gorm.Model
	Name         string `gorm:"not null;type:varchar(100);uniqueIndex"`
	CategoryID   uint
	Category     Category `gorm:"foreignKey:CategoryID"`
	DepartMentID uint
	Department   auth.Department `gorm:"foreignKey:DepartMentID"`
	Description  string
	stock        int
	Price        int
	UserID       uint
	User         auth.User `gorm:"foreignKey:UserID"`
}
type Service struct {
	gorm.Model
	Name       string `gorm:"not null;type:varchar(100);uniqueIndex"`
	CategoryID uint
	Category   Category `gorm:"foreignKey:CategoryID"`
	Cost       int
}
type LabRequest struct {
	gorm.Model
	Name         string
	VisitID      uint
	Status       string
	Date         time.Time
	DepartMentID uint
	Department   auth.Department `gorm:"foreignKey:DepartMentID"`
	UserID       uint
	User         auth.User `gorm:"foreignKey:UserID"`
}
type LabResult struct {
	LabRequestID uint
	LabRequest   LabRequest `gorm:"foreignKey:LabRequestID"`
	UserID       uint
	User         auth.User `gorm:"foreignKey:UserID"`
	VisitID      uint
}
type Sale struct {
	gorm.Model
	VisitID        uint
	DepartMentID   uint
	Department     auth.Department `gorm:"foreignKey:DepartMentID"`
	PrescriptionID uint
	Prescription   Prescription `gorm:"foreignKey:PrescriptionID"`
	Date           time.Time
	UserID         uint
	User           auth.User `gorm:"foreignKey:UserID"`
}
type SaleItem struct {
	gorm.Model
	SaleID     uint
	ProductID  uint
	Product    Product `gorm:"foreignKey:ProductID"`
	ServicesID uint
	Service    Service `gorm:"foreignKey:ServicesID"`
	VisitID    uint
}
type Invoice struct {
	gorm.Model
	VisitID uint
	Visit   auth.PatientVisit

	SaleID uint
	Sale   Sale

	TotalAmount int

	UserID uint
	User   auth.User
}
