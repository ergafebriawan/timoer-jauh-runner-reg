package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"backend/db"
)

// ===== ADMIN USERS =====

type AdminUser struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash,omitempty"`
	FullName     string `json:"full_name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
}

func GetAdminUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Conn.Query(`SELECT id, username, COALESCE(full_name,''), COALESCE(email,''), COALESCE(role,'admin') FROM admin_users ORDER BY id`)
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch admin users"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []AdminUser
	for rows.Next() {
		var u AdminUser
		rows.Scan(&u.ID, &u.Username, &u.FullName, &u.Email, &u.Role)
		users = append(users, u)
	}
	if users == nil {
		users = []AdminUser{}
	}
	json.NewEncoder(w).Encode(users)
}

func CreateAdminUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var u AdminUser
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	_, err := db.Conn.Exec(`INSERT INTO admin_users (username, password_hash, full_name, email, role) VALUES ($1, $2, $3, $4, $5)`,
		u.Username, u.PasswordHash, u.FullName, u.Email, u.Role)
	if err != nil {
		http.Error(w, `{"error": "Gagal membuat user: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Admin user created"})
}

func UpdateAdminUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var u AdminUser
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	if u.PasswordHash != "" {
		db.Conn.Exec(`UPDATE admin_users SET username=$1, password_hash=$2, full_name=$3, email=$4, role=$5 WHERE id=$6`,
			u.Username, u.PasswordHash, u.FullName, u.Email, u.Role, id)
	} else {
		db.Conn.Exec(`UPDATE admin_users SET username=$1, full_name=$2, email=$3, role=$4 WHERE id=$5`,
			u.Username, u.FullName, u.Email, u.Role, id)
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Admin user updated"})
}

func DeleteAdminUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	db.Conn.Exec(`DELETE FROM admin_users WHERE id=$1`, id)
	json.NewEncoder(w).Encode(map[string]string{"message": "Admin user deleted"})
}

// ===== SITE SETTINGS =====

type SiteSettings struct {
	ID         int    `json:"id"`
	BgImageUrl string `json:"bg_image_url"`
}

func GetSiteSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var s SiteSettings
	err := db.Conn.QueryRow(`SELECT id, COALESCE(bg_image_url,'') FROM site_settings WHERE id=1`).Scan(&s.ID, &s.BgImageUrl)
	if err != nil {
		s = SiteSettings{ID: 1, BgImageUrl: ""}
	}
	json.NewEncoder(w).Encode(s)
}

func UpdateSiteSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var s SiteSettings
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	_, err := db.Conn.Exec(`INSERT INTO site_settings (id, bg_image_url) VALUES (1, $1) ON CONFLICT (id) DO UPDATE SET bg_image_url=$1`, s.BgImageUrl)
	if err != nil {
		http.Error(w, `{"error": "Failed to update site settings"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Site settings updated"})
}

// ===== PAYMENT SETTINGS =====

type PaymentSetting struct {
	ID            int    `json:"id"`
	MethodName    string `json:"method_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	IsActive      bool   `json:"is_active"`
}

func GetPaymentSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Conn.Query(`SELECT id, COALESCE(method_name,''), COALESCE(account_number,''), COALESCE(account_name,''), COALESCE(is_active,true) FROM payment_settings ORDER BY id`)
	if err != nil {
		json.NewEncoder(w).Encode([]PaymentSetting{})
		return
	}
	defer rows.Close()

	var payments []PaymentSetting
	for rows.Next() {
		var p PaymentSetting
		rows.Scan(&p.ID, &p.MethodName, &p.AccountNumber, &p.AccountName, &p.IsActive)
		payments = append(payments, p)
	}
	if payments == nil {
		payments = []PaymentSetting{}
	}
	json.NewEncoder(w).Encode(payments)
}

func CreatePaymentSetting(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var p PaymentSetting
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	db.Conn.Exec(`INSERT INTO payment_settings (method_name, account_number, account_name, is_active) VALUES ($1,$2,$3,$4)`,
		p.MethodName, p.AccountNumber, p.AccountName, p.IsActive)
	json.NewEncoder(w).Encode(map[string]string{"message": "Payment method created"})
}

func UpdatePaymentSetting(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var p PaymentSetting
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	db.Conn.Exec(`UPDATE payment_settings SET method_name=$1, account_number=$2, account_name=$3, is_active=$4 WHERE id=$5`,
		p.MethodName, p.AccountNumber, p.AccountName, p.IsActive, id)
	json.NewEncoder(w).Encode(map[string]string{"message": "Payment method updated"})
}

func DeletePaymentSetting(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	db.Conn.Exec(`DELETE FROM payment_settings WHERE id=$1`, id)
	json.NewEncoder(w).Encode(map[string]string{"message": "Payment method deleted"})
}
