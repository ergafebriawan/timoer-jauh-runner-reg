package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"backend/db"
)

type Event struct {
	ID            int     `json:"id"`
	LogoUrl       string  `json:"logo_url"`
	EventName     string  `json:"event_name"`
	EventDate     string  `json:"event_date"`
	Motto         string  `json:"motto"`
	FlyerUrl      string  `json:"flyer_url"`
	TrackDistance  string  `json:"track_distance"`
	Benefits      string  `json:"benefits"`
	Quota         int     `json:"quota"`
	Price         float64 `json:"price"`
	IsActive      bool    `json:"is_active"`
	TicketStart   string  `json:"ticket_start"`
	TicketClose   string  `json:"ticket_close"`
	BibStart      int     `json:"bib_start"`
}

var defaultEvent = Event{
	ID: 1, EventName: "Anniversary 1 Timoer Jauh", TrackDistance: "5K Fun Run",
	Benefits: `[{"icon":"👕","label":"Jersey"},{"icon":"🏅","label":"Medali"},{"icon":"🥤","label":"Refreshment"}]`,
	Quota: 100, Price: 150000, IsActive: true, BibStart: 1,
}

const eventQuery = `SELECT id, COALESCE(logo_url,''), COALESCE(event_name,''), COALESCE(event_date,''), COALESCE(motto,''), COALESCE(flyer_url,''), COALESCE(track_distance,''), COALESCE(benefits,'[]'), COALESCE(quota,0), COALESCE(price,0), COALESCE(is_active,true), COALESCE(ticket_start,''), COALESCE(ticket_close,''), COALESCE(bib_start,1) FROM event WHERE id = 1`

func scanEvent(row *sql.Row) (Event, error) {
	var event Event
	err := row.Scan(&event.ID, &event.LogoUrl, &event.EventName, &event.EventDate, &event.Motto, &event.FlyerUrl, &event.TrackDistance, &event.Benefits, &event.Quota, &event.Price, &event.IsActive, &event.TicketStart, &event.TicketClose, &event.BibStart)
	return event, err
}

func GetEvent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	event, err := scanEvent(db.Conn.QueryRow(eventQuery))
	if err != nil {
		if err == sql.ErrNoRows {
			json.NewEncoder(w).Encode(defaultEvent)
			return
		}
		http.Error(w, `{"error": "Failed to fetch event: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	var registered int
	db.Conn.QueryRow(`SELECT COUNT(*) FROM participants`).Scan(&registered)
	event.Quota = event.Quota - registered
	if event.Quota < 0 {
		event.Quota = 0
	}

	json.NewEncoder(w).Encode(event)
}

func GetEventRaw(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	event, err := scanEvent(db.Conn.QueryRow(eventQuery))
	if err != nil {
		json.NewEncoder(w).Encode(defaultEvent)
		return
	}
	json.NewEncoder(w).Encode(event)
}

func UpdateEvent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var event Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	_, err := db.Conn.Exec(`
		INSERT INTO event (id, logo_url, event_name, event_date, motto, flyer_url, track_distance, benefits, quota, price, is_active, ticket_start, ticket_close, bib_start)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET
			logo_url=$1, event_name=$2, event_date=$3, motto=$4, flyer_url=$5, track_distance=$6, benefits=$7, quota=$8, price=$9, is_active=$10, ticket_start=$11, ticket_close=$12, bib_start=$13`,
		event.LogoUrl, event.EventName, event.EventDate, event.Motto, event.FlyerUrl, event.TrackDistance, event.Benefits, event.Quota, event.Price, event.IsActive, event.TicketStart, event.TicketClose, event.BibStart)

	if err != nil {
		http.Error(w, `{"error": "Failed to update event: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Event updated successfully"})
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	r.ParseMultipartForm(10 << 20)

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error": "File tidak ditemukan"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true}
	if !allowed[ext] {
		http.Error(w, `{"error": "Format file tidak didukung"}`, http.StatusBadRequest)
		return
	}

	uploadDir := "uploads"
	os.MkdirAll(uploadDir, os.ModePerm)

	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), header.Filename)
	filePath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, `{"error": "Gagal menyimpan file"}`, http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	url := fmt.Sprintf("http://localhost:8085/uploads/%s", filename)
	json.NewEncoder(w).Encode(map[string]string{"url": url})
}
