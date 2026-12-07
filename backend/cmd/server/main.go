package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"shoira/internal/config"
	"shoira/internal/db"
	"shoira/internal/handlers"
	"shoira/internal/models"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer func() { _ = database.Close() }()

	authH := &handlers.AuthHandler{DB: database, JWTSecret: cfg.JWTSecret}
	sanH := &handlers.SanatoriumHandler{DB: database}
	propH := &handlers.PropertyHandler{DB: database}
	bookH := &handlers.BookingHandler{DB: database}

	mux := http.NewServeMux()

	// Auth & Users
	mux.HandleFunc("POST /api/v1/auth/register", authH.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)
	mux.HandleFunc("GET /api/v1/me", handlers.RequireAuth(cfg.JWTSecret, authH.Me))
	mux.HandleFunc("POST /api/v1/admin/users", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin}, authH.AdminCreateUser))
	mux.HandleFunc("GET /api/v1/admin/users", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin}, authH.AdminListUsers))

	// Sanatoriums & Amenities
	mux.HandleFunc("GET /api/v1/sanatoriums", sanH.List)
	mux.HandleFunc("POST /api/v1/admin/sanatoriums", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin}, sanH.Create))
	mux.HandleFunc("GET /api/v1/amenities", propH.ListAmenities)

	// Properties, Rooms, Pricing & Exact Location
	mux.HandleFunc("GET /api/v1/properties", propH.List)
	mux.HandleFunc("GET /api/v1/properties/{id}", propH.Get)
	mux.HandleFunc("POST /api/v1/properties", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin, models.RoleHost}, propH.Create))
	mux.HandleFunc("PUT /api/v1/properties/{id}", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin, models.RoleHost}, propH.Update))
	mux.HandleFunc("POST /api/v1/properties/{id}/rooms", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin, models.RoleHost}, propH.AddRoom))
	mux.HandleFunc("PATCH /api/v1/admin/properties/{id}/pricing", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin}, propH.AdminUpdatePricing))
	mux.HandleFunc("PATCH /api/v1/admin/properties/{id}/location", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin}, propH.AdminUpdateLocation))

	// Bookings / Dates / Admin Connection
	mux.HandleFunc("GET /api/v1/properties/{id}/availability", bookH.GetAvailability)
	mux.HandleFunc("POST /api/v1/bookings", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleGuest, models.RoleAdmin}, bookH.Create))
	mux.HandleFunc("PATCH /api/v1/bookings/{id}/dates", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleGuest, models.RoleAdmin}, bookH.UpdateDates))
	mux.HandleFunc("PATCH /api/v1/bookings/{id}/cancel", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleGuest, models.RoleAdmin}, bookH.Cancel))
	mux.HandleFunc("PATCH /api/v1/admin/bookings/{id}/connect", handlers.RequireRoles(cfg.JWTSecret, []string{models.RoleAdmin}, bookH.AdminConnect))
	mux.HandleFunc("GET /api/v1/bookings/my", handlers.RequireAuth(cfg.JWTSecret, bookH.MyBookings))

	// Optional static SPA serving (after building frontend)
	if info, err := os.Stat(cfg.StaticDir); err == nil && info.IsDir() {
		fs := http.FileServer(http.Dir(cfg.StaticDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			path := filepath.Join(cfg.StaticDir, filepath.Clean(r.URL.Path))
			if st, err := os.Stat(path); err == nil && !st.IsDir() {
				fs.ServeHTTP(w, r)
				return
			}
			http.ServeFile(w, r, filepath.Join(cfg.StaticDir, "index.html"))
		})
	}

	log.Printf("Server listening on %s (SQLite: %s)", cfg.Addr, cfg.DBPath)
	if err := http.ListenAndServe(cfg.Addr, handlers.WithCORS(mux)); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
