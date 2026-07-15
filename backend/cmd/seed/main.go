package main

import (
	"fmt"
	"log"
	"time"

	"backend/db"
)

func main() {
	db.InitDB()

	fmt.Println("Seeding admin user...")
	_, err := db.Conn.Exec(`
		INSERT INTO admin_users (username, password_hash, full_name, email, role) 
		VALUES ('admin', 'timoerjauh', 'Administrator', 'admin@timoerjauh.com', 'superadmin') 
		ON CONFLICT (username) DO NOTHING`)
	if err != nil {
		log.Printf("Warning seeding admin: %v\n", err)
	}

	fmt.Println("Seeding default event...")
	_, err = db.Conn.Exec(`
		INSERT INTO event (id, logo_url, event_name, event_date, motto, flyer_url, track_distance, benefits, quota, price, is_active, ticket_start, ticket_close) 
		VALUES (1, '', 'Anniversary 1 Timoer Jauh', '10 Oktober 2026', 'Berlari Bersama, Merayakan Satu Tahun Perjalanan', '', '5K Fun Run', '[{"icon":"👕","label":"Jersey"},{"icon":"🏅","label":"Medali"},{"icon":"🥤","label":"Refreshment"}]', 100, 150000, true, '', '') 
		ON CONFLICT (id) DO NOTHING`)
	if err != nil {
		log.Printf("Warning seeding event: %v\n", err)
	}

	fmt.Println("Seeding site settings...")
	_, err = db.Conn.Exec(`INSERT INTO site_settings (id, bg_image_url) VALUES (1, '') ON CONFLICT (id) DO NOTHING`)
	if err != nil {
		log.Printf("Warning seeding site settings: %v\n", err)
	}

	fmt.Println("Seeding dummy participants...")
	dummyQuery := `
		INSERT INTO participants (full_name, bib_name, nik, email, whatsapp, address, emergency_contact_name, emergency_contact_phone, status, created_at) 
		VALUES 
		('John Doe', 'JD Runner', '3201010101010001', 'john@example.com', '081234567890', 'Jakarta', 'Jane Doe', '081299999999', 'PAID', $1),
		('Budi Santoso', 'Budi S', '3201010101010002', 'budi@example.com', '085600001111', 'Bandung', 'Andi', '085600002222', 'PENDING', $2)
		ON CONFLICT (nik) DO NOTHING`

	now := time.Now()
	_, err = db.Conn.Exec(dummyQuery, now, now.Add(-time.Hour*24))
	if err != nil {
		log.Printf("Warning seeding participants: %v\n", err)
	}

	fmt.Println("Seeding completed successfully!")
}
