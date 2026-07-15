package handlers

import (
	"encoding/json"
	"net/http"

	"backend/db"
)

type MidtransSettings struct {
	ServerKey    string `json:"server_key"`
	ClientKey    string `json:"client_key"`
	IsProduction bool   `json:"is_production"`
}

func GetMidtransSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var m MidtransSettings
	err := db.Conn.QueryRow(`SELECT COALESCE(server_key,''), COALESCE(client_key,''), COALESCE(is_production,false) FROM midtrans_settings WHERE id=1`).
		Scan(&m.ServerKey, &m.ClientKey, &m.IsProduction)
	if err != nil {
		m = MidtransSettings{}
	}

	json.NewEncoder(w).Encode(m)
}

func UpdateMidtransSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var m MidtransSettings
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	_, err := db.Conn.Exec(`
		UPDATE midtrans_settings 
		SET server_key=$1, client_key=$2, is_production=$3, updated_at=CURRENT_TIMESTAMP 
		WHERE id=1`,
		m.ServerKey, m.ClientKey, m.IsProduction)
	if err != nil {
		http.Error(w, `{"error": "Failed to update midtrans settings"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Midtrans settings updated"})
}
