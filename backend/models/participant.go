package models

import "time"

type Participant struct {
	ID                    int       `json:"id"`
	FullName              string    `json:"full_name"`
	BibName               string    `json:"bib_name"`
	NIK                   string    `json:"nik"`
	Email                 string    `json:"email"`
	Whatsapp              string    `json:"whatsapp"`
	Address               string    `json:"address"`
	EmergencyContactName  string    `json:"emergency_contact_name"`
	EmergencyContactPhone string    `json:"emergency_contact_phone"`
	Status                string    `json:"status"`
	CreatedAt             time.Time `json:"created_at"`
	BibNumber             int       `json:"bib_number"`
}
