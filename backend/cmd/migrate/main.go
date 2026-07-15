package main

import (
	"fmt"
	"log"

	"backend/db"
)

func main() {
	db.InitDB()

	fmt.Println("Running database migrations...")

	// Base tables
	statements := []string{
		// admin_users
		`CREATE TABLE IF NOT EXISTS admin_users (
			id SERIAL PRIMARY KEY,
			username VARCHAR(50) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)`,
		// participants
		`CREATE TABLE IF NOT EXISTS participants (
			id SERIAL PRIMARY KEY,
			full_name VARCHAR(100) NOT NULL,
			bib_name VARCHAR(50) NOT NULL,
			nik VARCHAR(20) UNIQUE NOT NULL,
			email VARCHAR(100) NOT NULL,
			whatsapp VARCHAR(20) NOT NULL,
			address TEXT NOT NULL,
			emergency_contact_name VARCHAR(100) NOT NULL,
			emergency_contact_phone VARCHAR(50),
			status VARCHAR(20) DEFAULT 'PENDING',
			virtual_account VARCHAR(100),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		// event
		`CREATE TABLE IF NOT EXISTS event (
			id SERIAL PRIMARY KEY,
			logo_url VARCHAR(500) DEFAULT '',
			event_name VARCHAR(255) NOT NULL DEFAULT 'Anniversary 1 Timoer Jauh',
			event_date VARCHAR(100) DEFAULT '',
			motto VARCHAR(500) DEFAULT '',
			flyer_url VARCHAR(500) DEFAULT '',
			track_distance VARCHAR(100) DEFAULT '5K Fun Run',
			benefits TEXT DEFAULT '[]',
			quota INTEGER DEFAULT 100,
			price DECIMAL(10, 2) DEFAULT 150000,
			is_active BOOLEAN DEFAULT true,
			ticket_start VARCHAR(100) DEFAULT '',
			ticket_close VARCHAR(100) DEFAULT '',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		// site_settings
		`CREATE TABLE IF NOT EXISTS site_settings (
			id SERIAL PRIMARY KEY,
			bg_image_url VARCHAR(500) DEFAULT '',
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		// payment_settings
		`CREATE TABLE IF NOT EXISTS payment_settings (
			id SERIAL PRIMARY KEY,
			method_name VARCHAR(100) NOT NULL DEFAULT '',
			account_number VARCHAR(100) DEFAULT '',
			account_name VARCHAR(100) DEFAULT '',
			is_active BOOLEAN DEFAULT true,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		// midtrans_settings
		`CREATE TABLE IF NOT EXISTS midtrans_settings (
			id SERIAL PRIMARY KEY,
			server_key VARCHAR(255) DEFAULT '',
			client_key VARCHAR(255) DEFAULT '',
			is_production BOOLEAN DEFAULT false,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`INSERT INTO midtrans_settings (id, server_key, client_key, is_production) 
		VALUES (1, '', '', false)
		ON CONFLICT (id) DO NOTHING`,
		// cleanup
		`DROP TABLE IF EXISTS event_settings`,
	}

	for _, stmt := range statements {
		_, err := db.Conn.Exec(stmt)
		if err != nil {
			log.Printf("  [WARN] %v\n", err)
		}
	}

	// Add missing columns to existing tables (safe to re-run)
	alterStatements := []string{
		`ALTER TABLE admin_users ADD COLUMN IF NOT EXISTS full_name VARCHAR(100) DEFAULT ''`,
		`ALTER TABLE admin_users ADD COLUMN IF NOT EXISTS email VARCHAR(100) DEFAULT ''`,
		`ALTER TABLE admin_users ADD COLUMN IF NOT EXISTS role VARCHAR(20) DEFAULT 'admin'`,
		`ALTER TABLE event ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true`,
		`ALTER TABLE event ADD COLUMN IF NOT EXISTS ticket_start VARCHAR(100) DEFAULT ''`,
		`ALTER TABLE event ADD COLUMN IF NOT EXISTS ticket_close VARCHAR(100) DEFAULT ''`,
		`ALTER TABLE event ADD COLUMN IF NOT EXISTS bib_start INTEGER DEFAULT 1`,
		`ALTER TABLE participants ADD COLUMN IF NOT EXISTS bib_number INTEGER DEFAULT 0`,
	}

	for _, stmt := range alterStatements {
		_, err := db.Conn.Exec(stmt)
		if err != nil {
			log.Printf("  [ALTER WARN] %v\n", err)
		}
	}

	fmt.Println("Migration completed successfully!")
}
