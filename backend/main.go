package main

import (
	"fmt"
	"log"
	"net/http"

	"backend/db"
	"backend/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	db.InitDB()

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:5174", "http://localhost:3000", "http://localhost:8085"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// Public Routes
	r.Post("/api/register", handlers.Register)
	r.Post("/api/payment/callback", handlers.WebhookDANA)

	// Event Routes (public)
	r.Get("/api/event", handlers.GetEvent)
	r.Get("/api/site-settings", handlers.GetSiteSettings)

	// File Upload
	r.Post("/api/upload", handlers.UploadFile)

	// Serve uploaded files
	fileServer := http.FileServer(http.Dir("uploads"))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", fileServer))

	// Register & CheckIn
	r.Post("/api/register", handlers.Register)
	r.Post("/api/checkin", handlers.CheckIn)
	
	// Webhooks
	r.Post("/api/webhook/dana", handlers.WebhookDANA)
	r.Post("/api/webhook/midtrans", handlers.WebhookMidtrans)

	// Public Data
	r.Get("/api/event", handlers.GetEvent)
	r.Get("/api/site-settings", handlers.GetSiteSettings)
	r.Get("/api/payments", handlers.GetPaymentSettings)

	// Admin API
	r.Route("/api/admin", func(r chi.Router) {
		r.Get("/participants", handlers.GetParticipants)
		r.Get("/stats", handlers.GetStats)
		r.Put("/participants/{id}", handlers.UpdateParticipant)
		r.Delete("/participants/{id}", handlers.DeleteParticipant)
		
		r.Get("/event", handlers.GetEventRaw) // Get without quota calculation for admin
		r.Put("/event", handlers.UpdateEvent)
		
		// Admin Users
		r.Get("/users", handlers.GetAdminUsers)
		r.Post("/users", handlers.CreateAdminUser)
		r.Put("/users/{id}", handlers.UpdateAdminUser)
		r.Delete("/users/{id}", handlers.DeleteAdminUser)
		
		// Site Settings
		r.Get("/site-settings", handlers.GetSiteSettings)
		r.Put("/site-settings", handlers.UpdateSiteSettings)
		
		// Payment Methods
		r.Get("/payments", handlers.GetPaymentSettings)
		r.Post("/payments", handlers.CreatePaymentSetting)
		r.Put("/payments/{id}", handlers.UpdatePaymentSetting)
		r.Delete("/payments/{id}", handlers.DeletePaymentSetting)

		// Midtrans API
		r.Get("/midtrans", handlers.GetMidtransSettings)
		r.Put("/midtrans", handlers.UpdateMidtransSettings)
	})
	fmt.Println("Server running on port 8085...")
	log.Fatal(http.ListenAndServe(":8085", r))
}
