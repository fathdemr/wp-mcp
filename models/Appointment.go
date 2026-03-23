package models

import "time"

type AppointmentStatus string

const (
	StatusPending   AppointmentStatus = "pending"
	StatusConfirmed AppointmentStatus = "confirmed"
	StatusCancelled AppointmentStatus = "cancelled"
	StatusCompleted AppointmentStatus = "completed"
)

// Appointment randevuları db'de tutan modele karşılık gelir.
type Appointment struct {
	ID          uint              `gorm:"primarykey" json:"id"`
	Date        time.Time         `gorm:"not null" json:"date"`
	Time        string            `gorm:"not null" json:"time"`
	PatientName string            `json:"patient_name"`
	Phone       string            `gorm:"not null;index" json:"phone"`
	Status      AppointmentStatus `gorm:"default:'pending'" json:"status"`
	Notes       string            `gorm:"type:text" json:"notes"`
	RawMessage  string            `gorm:"type:text" json:"raw_message"`
	Confidence  float64           `json:"confidence"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type ParseResult struct {
	Appointment       *Appointment
	Confidence        float64
	NeedsConfirmation bool
	Errors            []string
}
