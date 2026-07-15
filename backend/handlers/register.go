package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"backend/db"
)

type RegisterRequest struct {
	FullName              string `json:"full_name"`
	BibName               string `json:"bib_name"`
	NIK                   string `json:"nik"`
	Email                 string `json:"email"`
	Whatsapp              string `json:"whatsapp"`
	Address               string `json:"address"`
	EmergencyContactName  string `json:"emergency_contact_name"`
	EmergencyContactPhone string `json:"emergency_contact_phone"`
}

type RegisterResponse struct {
	Message        string `json:"message"`
	ParticipantID  int    `json:"participant_id,omitempty"`
	BibNumber      int    `json:"bib_number,omitempty"`
	VirtualAccount string `json:"virtual_account,omitempty"`
	SnapToken      string `json:"snap_token,omitempty"`
	ClientKey      string `json:"client_key,omitempty"`
	Error          string `json:"error,omitempty"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(RegisterResponse{Error: "Invalid request payload"})
		return
	}

	if req.NIK == "" || req.FullName == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(RegisterResponse{Error: "NIK and Full Name are required"})
		return
	}

	// Get bib_start from event settings
	bibStart := 1
	db.Conn.QueryRow(`SELECT COALESCE(bib_start, 1) FROM event WHERE id = 1`).Scan(&bibStart)

	// Count existing participants to calculate next BIB number
	var count int
	db.Conn.QueryRow(`SELECT COUNT(*) FROM participants`).Scan(&count)
	bibNumber := bibStart + count

	// Insert into DB with auto-generated bib_number
	sqlStatement := `
		INSERT INTO participants (full_name, bib_name, nik, email, whatsapp, address, emergency_contact_name, emergency_contact_phone, status, bib_number)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'PENDING', $9)
		RETURNING id`

	id := 0
	err = db.Conn.QueryRow(sqlStatement, req.FullName, req.BibName, req.NIK, req.Email, req.Whatsapp, req.Address, req.EmergencyContactName, req.EmergencyContactPhone, bibNumber).Scan(&id)

	if err != nil {
		log.Println("DB Insert Error:", err)
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(RegisterResponse{Error: "Failed to register. NIK might already be registered."})
		return
	}

	// Midtrans Snap Token Generation
	var serverKey, clientKey string
	var isProduction bool
	db.Conn.QueryRow(`SELECT COALESCE(server_key,''), COALESCE(client_key,''), COALESCE(is_production,false) FROM midtrans_settings WHERE id=1`).Scan(&serverKey, &clientKey, &isProduction)

	snapToken := ""
	if serverKey != "" {
		// Get Event Price
		var price float64
		db.Conn.QueryRow(`SELECT COALESCE(price,0) FROM event WHERE id=1`).Scan(&price)

		snapURL := "https://app.sandbox.midtrans.com/snap/v1/transactions"
		if isProduction {
			snapURL = "https://app.midtrans.com/snap/v1/transactions"
		}

		payload := map[string]interface{}{
			"transaction_details": map[string]interface{}{
				"order_id":     fmt.Sprintf("TJR-%d", id),
				"gross_amount": price,
			},
			"customer_details": map[string]interface{}{
				"first_name": req.FullName,
				"email":      req.Email,
				"phone":      req.Whatsapp,
			},
		}
		
		payloadBytes, _ := json.Marshal(payload)
		reqMidtrans, err := http.NewRequest("POST", snapURL, bytes.NewBuffer(payloadBytes))
		if err == nil {
			reqMidtrans.Header.Set("Content-Type", "application/json")
			reqMidtrans.Header.Set("Accept", "application/json")
			reqMidtrans.SetBasicAuth(serverKey, "")

			client := &http.Client{}
			respMidtrans, err := client.Do(reqMidtrans)
			if err == nil {
				defer respMidtrans.Body.Close()
				var resMidtrans map[string]interface{}
				json.NewDecoder(respMidtrans.Body).Decode(&resMidtrans)
				if token, ok := resMidtrans["token"].(string); ok {
					snapToken = token
				}
			} else {
				log.Println("Midtrans Error:", err)
			}
		}
	}

	virtualAccount := "3901" + req.Whatsapp // fallback for manual if needed

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(RegisterResponse{
		Message:        fmt.Sprintf("Registration successful. BIB Number: %d", bibNumber),
		ParticipantID:  id,
		BibNumber:      bibNumber,
		VirtualAccount: virtualAccount,
		SnapToken:      snapToken,
		ClientKey:      clientKey,
	})
}
