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

	DoctorID uint
	Doctor   auth.User `gorm:"foreignKey:DoctorID"`
}
type Prescription struct {
	gorm.Model
	ConsultationID uint
	Consultation   Consultation `gorm:"foreignKey:ConsultationID"`
	Diagnosis      string
	Notes          string
	History        string
	Status         string
	Items          []PrescriptionItem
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
	Name        string `gorm:"not null;type:varchar(100);uniqueIndex"`
	Description string
	CreatedBy   uint
	Creator     auth.User `gorm:"foreignKey:CreatedBy"`
}
type Product struct {
	gorm.Model
	Name        string `gorm:"not null;type:varchar(100);uniqueIndex"`
	CategoryID  uint
	Category    Category `gorm:"foreignKey:CategoryID"`
	ExpiryDate  time.Time
	Strength    string
	Formulation string
	Description string
	Stock       int
	Price       int
	Status      string
	CreatedByID uint
	Creator     auth.User `gorm:"foreignKey:CreatedByID"`
}
type Service struct {
	gorm.Model
	Name        string `gorm:"not null;type:varchar(100);uniqueIndex"`
	CategoryID  uint
	Category    Category `gorm:"foreignKey:CategoryID"`
	Cost        int
	CreatedByID uint
	Creator     auth.User `gorm:"foreignKey:CreatedByID"`
}
type LabRequest struct {
	gorm.Model
	Name           string
	VisitID        uint
	PatientVisit   auth.PatientVisit `gorm:"foreignKey:VisitID"`
	ConsultationID uint
	Consultation   Consultation `gorm:"foreignKey:ConsultationID"`
	Status         string
	Date           time.Time
}
type LabResult struct {
	gorm.Model
	LabRequestID    uint
	LabRequest      LabRequest `gorm:"foreignKey:LabRequestID"`
	TechnologistID  uint
	LabTechnologist auth.User `gorm:"foreignKey:TechnologistID"`
	Findings        string
	Explanation     string
}
type Invoice struct {
	gorm.Model
	VisitID       uint
	Total         int
	Status        string `gorm:"not null,type:enum('product','service')"`
	SellerID      uint
	Seller        auth.User `gorm:"foreignKey:SellerID"`
	PaymentMethod string
}
type InvoiceItem struct {
	gorm.Model
	InvoiceID uint

	ItemType string // "product" or "service"

	ProductID *uint
	ServiceID *uint

	Quantity int
	Price    int
}
