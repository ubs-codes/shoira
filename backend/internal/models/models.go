package models

import "time"

const (
	RoleAdmin = "admin"
	RoleHost  = "host"
	RoleGuest = "guest"
)

type User struct {
	ID           int64     `json:"id"`
	FullName     string    `json:"full_name"`
	Phone        string    `json:"phone"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Age          int       `json:"age"`
	CreatedAt    time.Time `json:"created_at"`
}

type Sanatorium struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Region    string  `json:"region"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Amenity struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Icon    string `json:"icon"`
	Details string `json:"details,omitempty"`
}

type Room struct {
	ID          int64  `json:"id"`
	PropertyID  int64  `json:"property_id"`
	Name        string `json:"name"`
	Capacity    int    `json:"capacity"`
	PricePerDay int    `json:"price_per_day"`
	Description string `json:"description"`
}

type Property struct {
	ID             int64     `json:"id"`
	HostID         int64     `json:"host_id"`
	HostName       string    `json:"host_name,omitempty"`
	HostPhone      string    `json:"host_phone,omitempty"`
	SanatoriumID   int64     `json:"sanatorium_id"`
	SanatoriumName string    `json:"sanatorium_name,omitempty"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	ExactAddress   string    `json:"exact_address"`
	LocationNotes  string    `json:"location_notes"`
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	DistanceMeters int       `json:"distance_meters"`
	PricePerDay    int       `json:"price_per_day"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	Amenities      []Amenity `json:"amenities,omitempty"`
	Rooms          []Room    `json:"rooms,omitempty"`
}

type Booking struct {
	ID                int64     `json:"id"`
	PropertyID        int64     `json:"property_id"`
	PropertyTitle     string    `json:"property_title,omitempty"`
	RoomID            *int64    `json:"room_id,omitempty"`
	RoomName          string    `json:"room_name,omitempty"`
	GuestID           int64     `json:"guest_id"`
	GuestName         string    `json:"guest_name,omitempty"`
	GuestPhone        string    `json:"guest_phone,omitempty"`
	HostName          string    `json:"host_name,omitempty"`
	HostPhone         string    `json:"host_phone,omitempty"`
	AssignedByAdminID *int64    `json:"assigned_by_admin_id,omitempty"`
	StartDate         string    `json:"start_date"`
	EndDate           string    `json:"end_date"`
	Status            string    `json:"status"`
	AdminNote         string    `json:"admin_note"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type DateRange struct {
	BookingID int64  `json:"booking_id"`
	RoomID    *int64 `json:"room_id,omitempty"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `json:"status"`
}
