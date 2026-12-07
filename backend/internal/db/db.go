package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"shoira/internal/auth"

	_ "modernc.org/sqlite"
)

//go:embed migrations/001_init.sql
var initMigrationSQL string

// Open initializes the SQLite database connection, runs migrations, and seeds initial data if empty.
func Open(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	}
	for _, p := range pragmas {
		if _, err := database.Exec(p); err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("exec %s: %w", p, err)
		}
	}

	if _, err := database.Exec(initMigrationSQL); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("run migration: %w", err)
	}

	if err := seedIfEmpty(database); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("seed database: %w", err)
	}

	return database, nil
}

func seedIfEmpty(database *sql.DB) error {
	var userCount int
	if err := database.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount); err != nil {
		return err
	}
	if userCount > 0 {
		return nil
	}

	adminPass, err := auth.HashPassword("admin123")
	if err != nil {
		return err
	}
	userPass, err := auth.HashPassword("123456")
	if err != nil {
		return err
	}

	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Seed users (Admin, 2 Hosts, 2 Guests with varied ages)
	_, err = tx.Exec(`
		INSERT INTO users (id, full_name, phone, password_hash, role, age) VALUES
		(1, 'Aziza Karimova (Admin)', '+998901000001', ?, 'admin', 34),
		(2, 'Olimjon Toshmatov', '+998901000002', ?, 'host', 52),
		(3, 'Dilnoza Rahimova', '+998901000003', ?, 'host', 46),
		(4, 'Rustam Sobirov', '+998901000004', ?, 'guest', 65),
		(5, 'Madina Alimova', '+998901000005', ?, 'guest', 27)
	`, adminPass, userPass, userPass, userPass, userPass)
	if err != nil {
		return err
	}

	// 2. Seed sanatoriums
	_, err = tx.Exec(`
		INSERT INTO sanatoriums (id, name, region, address, latitude, longitude) VALUES
		(1, 'Chortoq Sanatoriyasi', 'Namangan viloyati', 'Chortoq tumani, Shifo ko''chasi 1', 41.0695, 71.8251),
		(2, 'Zomin Sanatoriyasi', 'Jizzax viloyati', 'Zomin tumani, O''riklisoy hududi', 39.8452, 68.4573),
		(3, 'Botanika Sanatoriyasi', 'Toshkent viloyati', 'Qibray tumani, Botanika qo''rg''oni', 41.3917, 69.4189)
	`)
	if err != nil {
		return err
	}

	// 3. Seed amenities
	_, err = tx.Exec(`
		INSERT INTO amenities (id, name, icon) VALUES
		(1, 'Issiq suv (24/7)', 'droplet'),
		(2, 'Shaxsiy sanuzel', 'bath'),
		(3, 'Oshxona', 'utensils'),
		(4, 'Wi-Fi internet', 'wifi'),
		(5, 'Konditsioner', 'wind'),
		(6, 'Keng hovli va so''ri', 'trees'),
		(7, 'Avtoturargoh', 'car'),
		(8, 'Isitish tizimi', 'flame')
	`)
	if err != nil {
		return err
	}

	// 4. Seed properties around sanatoriums
	_, err = tx.Exec(`
		INSERT INTO properties (id, host_id, sanatorium_id, title, description, exact_address, location_notes, latitude, longitude, distance_meters, price_per_day, is_active) VALUES
		(1, 2, 1, 'Chortoq Fayzli Mehmon Uyi', 'Sanatoriya darvozasi yaqinidagi tinch va shinam hovli uy. Putyovkasiz kunlik muolajaga qatnovchilar uchun juda qulay.', 'Chortoq tumani, Sog''lom avlod ko''chasi 14-uy', 'Chortoq sanatoriyasi asosiy kirish darvozasidan chapga 200 metr yurilganda, yashil darvozali ikki qavatli uy.', 41.0711, 71.8268, 220, 140000, 1),
		(2, 3, 1, 'Shifobaxsh Bog'' Xonadoni', 'Mevali bog'' ichida joylashgan, yoshi katta mehmonlar uchun zinapoyasiz birinchi qavatli xonalar.', 'Chortoq tumani, Bog''iston mahallasi 7-uy', 'Sanatoriya poliklinika eshigi ro''parasidagi ko''chadan 350 metr to''g''riga kiriladi. Dorixona yonidan o''ngga.', 41.0672, 71.8224, 380, 110000, 1),
		(3, 2, 2, 'Zomin Archazor Uyi', 'Tog'' havosiga boy, isitish tizimi kuchli va toza xonalarga ega mehmon uyi.', 'Zomin tumani, Archazor ko''chasi 22-uy', 'Zomin sanatoriyasi bekatidan 450 metr pastga tushiladi, ko''prikdan o''tib birinchi ko''cha.', 39.8485, 68.4601, 450, 180000, 1),
		(4, 3, 3, 'Botanika Qulay Xonadon', 'Toshkent yaqinidagi Botanika sanatoriyasiga piyoda 5 daqiqalik masofada joylashgan zamonaviy xonadon.', 'Qibray tumani, Shifokorlar ko''chasi 9-uy', 'Botanika sanatoriyasi markaziy darvozasidan o''ngga 300 metr, yangi asfalt ko''cha bo''ylab.', 41.3935, 69.4212, 300, 160000, 1)
	`)
	if err != nil {
		return err
	}

	// 5. Seed rooms
	_, err = tx.Exec(`
		INSERT INTO rooms (id, property_id, name, capacity, price_per_day, description) VALUES
		(1, 1, '1-xona (2 kishilik Lyuks)', 2, 160000, 'Alohida sanuzel, televizor va konditsioner bor'),
		(2, 1, '2-xona (3 kishilik Standart)', 3, 140000, 'Birinchi qavatda, keng karavotlar bilan'),
		(3, 2, 'Hovli tomon xona (2 kishilik)', 2, 110000, 'Zinapoyasiz kirish, keksalar uchun qulay'),
		(4, 3, 'Tog'' manzarali xona', 2, 180000, 'Issiq pol va shaxsiy dush mavjud'),
		(5, 4, 'Yorug'' xona (2 kishilik)', 2, 160000, 'Yangi ta''mirlangan, Wi-Fi tez ishlaydi')
	`)
	if err != nil {
		return err
	}

	// 6. Seed property amenities with clear explanations
	_, err = tx.Exec(`
		INSERT INTO property_amenities (property_id, amenity_id, details) VALUES
		(1, 1, 'Ariston orqali doimiy issiq suv'),
		(1, 2, 'Har bir xonada alohida dush va hojatxona'),
		(1, 3, 'Ovqat pishirish uchun barcha idish-tovoq bor'),
		(1, 4, 'Optik tolali Wi-Fi'),
		(1, 6, 'Soya-salqin so''ri mavjud'),
		(2, 1, 'Issiq va sovuq suv doimiy'),
		(2, 3, 'Umumiy toza oshxona'),
		(2, 6, 'Katta mevali bog'''),
		(2, 8, 'Qishda ham uy issiq bo''ladi'),
		(3, 1, '24/7 issiq suv'),
		(3, 2, 'Shaxsiy sanuzel'),
		(3, 5, 'Konditsioner va isitish'),
		(3, 7, 'Hovlida 3 ta mashina sig''adigan joy'),
		(4, 1, 'Doimiy issiq suv'),
		(4, 2, 'Yangi sanuzel'),
		(4, 4, 'Tezkor Wi-Fi'),
		(4, 5, 'Yozda salqin konditsioner')
	`)
	if err != nil {
		return err
	}

	// 7. Seed sample booking
	_, err = tx.Exec(`
		INSERT INTO bookings (id, property_id, room_id, guest_id, assigned_by_admin_id, start_date, end_date, status, admin_note) VALUES
		(1, 1, 2, 4, 1, '2026-12-05', '2026-12-12', 'confirmed', 'Xonadon egasi Olimjon aka bilan bog''landi, soat 10:00 da kutib oladi.')
	`)
	if err != nil {
		return err
	}

	return tx.Commit()
}
