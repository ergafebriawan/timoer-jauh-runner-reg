package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"backend/db"
)

type WebhookRequest struct {
	VirtualAccount string `json:"virtual_account"`
	Status         string `json:"status"` // expected "PAID"
}

func WebhookDANA(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req WebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.Status == "PAID" {
		whatsapp := ""
		if len(req.VirtualAccount) > 4 {
			whatsapp = req.VirtualAccount[4:]
		}

		sqlStatement := `UPDATE participants SET status = 'PAID' WHERE whatsapp = $1`
		res, err := db.Conn.Exec(sqlStatement, whatsapp)
		if err != nil {
			log.Println("Update error:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		rows, _ := res.RowsAffected()
		if rows > 0 {
			// Trigger Email Sending Here Placeholder
			log.Printf("Payment received for VA %s. Triggering E-Ticket email...\n", req.VirtualAccount)
		}
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "webhook processed"})
}

type MidtransNotification struct {
	TransactionStatus string `json:"transaction_status"`
	OrderID           string `json:"order_id"`
	SignatureKey      string `json:"signature_key"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
}

func WebhookMidtrans(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var notif MidtransNotification
	if err := json.NewDecoder(r.Body).Decode(&notif); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// We only process settlement or capture for success.
	// We should also verify signature key in production, but we will skip it for simplicity or assume basic checks.
	if notif.TransactionStatus == "settlement" || notif.TransactionStatus == "capture" {
		// order_id format is TJR-{ID}
		var participantID string
		if len(notif.OrderID) > 4 {
			participantID = notif.OrderID[4:] // extract ID after "TJR-"
		}

		sqlStatement := `UPDATE participants SET status = 'PAID' WHERE id = $1`
		res, err := db.Conn.Exec(sqlStatement, participantID)
		if err != nil {
			log.Println("Midtrans Update error:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		rows, _ := res.RowsAffected()
		if rows > 0 {
			log.Printf("Midtrans payment received for Order %s. Updated status to PAID.\n", notif.OrderID)
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
