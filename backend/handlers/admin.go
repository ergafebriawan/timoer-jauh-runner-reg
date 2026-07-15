package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"backend/db"
	"backend/models"
)

// List Participants
func GetParticipants(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Conn.Query(`SELECT id, full_name, bib_name, nik, email, whatsapp, COALESCE(address,''), COALESCE(emergency_contact_name,''), COALESCE(emergency_contact_phone,''), COALESCE(status,'PENDING'), created_at FROM participants ORDER BY created_at DESC`)
	if err != nil {
		log.Printf("[GetParticipants] Query error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var participants []models.Participant
	for rows.Next() {
		var p models.Participant
		err := rows.Scan(&p.ID, &p.FullName, &p.BibName, &p.NIK, &p.Email, &p.Whatsapp, &p.Address, &p.EmergencyContactName, &p.EmergencyContactPhone, &p.Status, &p.CreatedAt)
		if err != nil {
			log.Printf("[GetParticipants] Scan error: %v", err)
			continue
		}
		participants = append(participants, p)
	}

	if participants == nil {
		participants = []models.Participant{}
	}
	json.NewEncoder(w).Encode(participants)
}

// Dashboard Stats
func GetStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var total, paid, pending int
	db.Conn.QueryRow(`SELECT COUNT(*) FROM participants`).Scan(&total)
	db.Conn.QueryRow(`SELECT COUNT(*) FROM participants WHERE status = 'PAID'`).Scan(&paid)
	db.Conn.QueryRow(`SELECT COUNT(*) FROM participants WHERE status = 'PENDING'`).Scan(&pending)

	stats := map[string]int{
		"total_participants": total,
		"total_paid":         paid,
		"total_pending":      pending,
	}

	json.NewEncoder(w).Encode(stats)
}

type CheckInRequest struct {
	NIK string `json:"nik"`
}

// Check-in Scanner
func CheckIn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CheckInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var status string
	err := db.Conn.QueryRow(`SELECT status FROM participants WHERE nik = $1`, req.NIK).Scan(&status)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Ticket not found"})
		return
	}

	if status != "PAID" {
		w.WriteHeader(http.StatusPaymentRequired)
		json.NewEncoder(w).Encode(map[string]string{"error": "Ticket is not PAID yet"})
		return
	}

	_, err = db.Conn.Exec(`UPDATE participants SET status = 'CHECKED_IN' WHERE nik = $1`, req.NIK)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Check-in successful"})
}

// Update Participant - uses map to avoid time.Time parsing issues
func UpdateParticipant(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "Invalid ID"}`, http.StatusBadRequest)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[UpdateParticipant] Decode error: %v", err)
		http.Error(w, `{"error": "Invalid request payload"}`, http.StatusBadRequest)
		return
	}

	_, err = db.Conn.Exec(`
		UPDATE participants 
		SET full_name=$1, bib_name=$2, nik=$3, email=$4, whatsapp=$5, status=$6, address=$7, emergency_contact_name=$8, emergency_contact_phone=$9
		WHERE id=$10`,
		req["full_name"], req["bib_name"], req["nik"], req["email"], req["whatsapp"], req["status"], req["address"], req["emergency_contact_name"], req["emergency_contact_phone"], id)

	if err != nil {
		log.Printf("[UpdateParticipant] Exec error: %v", err)
		http.Error(w, `{"error": "Failed to update participant: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Participant updated successfully"})
}

// Delete Participant
func DeleteParticipant(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "Invalid ID"}`, http.StatusBadRequest)
		return
	}

	_, err = db.Conn.Exec("DELETE FROM participants WHERE id=$1", id)
	if err != nil {
		http.Error(w, `{"error": "Failed to delete participant"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Participant deleted successfully"})
}
