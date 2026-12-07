package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"shoira/internal/models"
)

type PropertyHandler struct {
	DB *sql.DB
}

func (h *PropertyHandler) ListAmenities(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, name, icon FROM amenities ORDER BY id ASC`)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Sharoitlarni olishda xatolik")
		return
	}
	defer rows.Close()

	list := make([]models.Amenity, 0)
	for rows.Next() {
		var a models.Amenity
		if err := rows.Scan(&a.ID, &a.Name, &a.Icon); err != nil {
			WriteError(w, http.StatusInternalServerError, "Ma'lumot o'qishda xatolik")
			return
		}
		list = append(list, a)
	}
	WriteJSON(w, http.StatusOK, list)
}

func (h *PropertyHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var where []string
	var args []any
	where = append(where, "p.is_active = 1")

	if sid := strings.TrimSpace(q.Get("sanatorium_id")); sid != "" {
		if id, err := strconv.ParseInt(sid, 10, 64); err == nil {
			where = append(where, "p.sanatorium_id = ?")
			args = append(args, id)
		}
	}
	if minP := strings.TrimSpace(q.Get("min_price")); minP != "" {
		if v, err := strconv.Atoi(minP); err == nil {
			where = append(where, "p.price_per_day >= ?")
			args = append(args, v)
		}
	}
	if maxP := strings.TrimSpace(q.Get("max_price")); maxP != "" {
		if v, err := strconv.Atoi(maxP); err == nil {
			where = append(where, "p.price_per_day <= ?")
			args = append(args, v)
		}
	}
	if compareRaw := strings.TrimSpace(q.Get("compare_ids")); compareRaw != "" {
		ids := parseInt64CSV(compareRaw)
		if len(ids) > 0 {
			where = append(where, "p.id IN ("+placeholders(len(ids))+")")
			for _, id := range ids {
				args = append(args, id)
			}
		}
	}
	if amenityRaw := strings.TrimSpace(q.Get("amenity_ids")); amenityRaw != "" {
		aIDs := parseInt64CSV(amenityRaw)
		for _, aid := range aIDs {
			where = append(where, "EXISTS (SELECT 1 FROM property_amenities pa WHERE pa.property_id = p.id AND pa.amenity_id = ?)")
			args = append(args, aid)
		}
	}

	orderBy := "p.price_per_day ASC, p.distance_meters ASC"
	switch q.Get("sort") {
	case "price_desc":
		orderBy = "p.price_per_day DESC, p.distance_meters ASC"
	case "distance_asc":
		orderBy = "p.distance_meters ASC, p.price_per_day ASC"
	}

	sqlQuery := fmt.Sprintf(`
		SELECT p.id, p.host_id, u.full_name, u.phone, p.sanatorium_id, s.name,
		       p.title, p.description, p.exact_address, p.location_notes,
		       p.latitude, p.longitude, p.distance_meters, p.price_per_day,
		       p.is_active, p.created_at
		FROM properties p
		JOIN users u ON u.id = p.host_id
		JOIN sanatoriums s ON s.id = p.sanatorium_id
		WHERE %s
		ORDER BY %s
	`, strings.Join(where, " AND "), orderBy)

	rows, err := h.DB.Query(sqlQuery, args...)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Xonadonlarni qidirishda xatolik")
		return
	}
	defer rows.Close()

	list := make([]models.Property, 0)
	for rows.Next() {
		var p models.Property
		var activeInt int
		if err := rows.Scan(
			&p.ID, &p.HostID, &p.HostName, &p.HostPhone, &p.SanatoriumID, &p.SanatoriumName,
			&p.Title, &p.Description, &p.ExactAddress, &p.LocationNotes,
			&p.Latitude, &p.Longitude, &p.DistanceMeters, &p.PricePerDay,
			&activeInt, &p.CreatedAt,
		); err != nil {
			WriteError(w, http.StatusInternalServerError, "Ma'lumotni o'qishda xatolik")
			return
		}
		p.IsActive = activeInt == 1
		list = append(list, p)
	}

	for i := range list {
		list[i].Amenities, _ = h.fetchAmenities(list[i].ID)
		list[i].Rooms, _ = h.fetchRooms(list[i].ID)
	}

	WriteJSON(w, http.StatusOK, list)
}

func (h *PropertyHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri xonadon ID")
		return
	}

	var p models.Property
	var activeInt int
	err = h.DB.QueryRow(`
		SELECT p.id, p.host_id, u.full_name, u.phone, p.sanatorium_id, s.name,
		       p.title, p.description, p.exact_address, p.location_notes,
		       p.latitude, p.longitude, p.distance_meters, p.price_per_day,
		       p.is_active, p.created_at
		FROM properties p
		JOIN users u ON u.id = p.host_id
		JOIN sanatoriums s ON s.id = p.sanatorium_id
		WHERE p.id = ?
	`, id).Scan(
		&p.ID, &p.HostID, &p.HostName, &p.HostPhone, &p.SanatoriumID, &p.SanatoriumName,
		&p.Title, &p.Description, &p.ExactAddress, &p.LocationNotes,
		&p.Latitude, &p.Longitude, &p.DistanceMeters, &p.PricePerDay,
		&activeInt, &p.CreatedAt,
	)
	if err == sql.ErrNoRows {
		WriteError(w, http.StatusNotFound, "Xonadon topilmadi")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Xonadon ma'lumotini olishda xatolik")
		return
	}
	p.IsActive = activeInt == 1
	p.Amenities, _ = h.fetchAmenities(p.ID)
	p.Rooms, _ = h.fetchRooms(p.ID)

	WriteJSON(w, http.StatusOK, p)
}

type propertyAmenityInput struct {
	AmenityID int64  `json:"amenity_id"`
	Details   string `json:"details"`
}

type upsertPropertyReq struct {
	HostID         int64                  `json:"host_id"`
	SanatoriumID   int64                  `json:"sanatorium_id"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description"`
	ExactAddress   string                 `json:"exact_address"`
	LocationNotes  string                 `json:"location_notes"`
	Latitude       float64                `json:"latitude"`
	Longitude      float64                `json:"longitude"`
	DistanceMeters int                    `json:"distance_meters"`
	PricePerDay    int                    `json:"price_per_day"`
	Amenities      []propertyAmenityInput `json:"amenities"`
}

func (h *PropertyHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	var req upsertPropertyReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}

	hostID := claims.UserID
	if claims.Role == models.RoleAdmin && req.HostID > 0 {
		hostID = req.HostID
	}

	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.ExactAddress) == "" || req.SanatoriumID <= 0 || req.PricePerDay <= 0 {
		WriteError(w, http.StatusBadRequest, "Sarlavha, sanatoriya, aniq manzil va kunlik narx majburiy")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Tranzaksiya xatoligi")
		return
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO properties (host_id, sanatorium_id, title, description, exact_address, location_notes, latitude, longitude, distance_meters, price_per_day)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, hostID, req.SanatoriumID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description),
		strings.TrimSpace(req.ExactAddress), strings.TrimSpace(req.LocationNotes),
		req.Latitude, req.Longitude, req.DistanceMeters, req.PricePerDay,
	)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Xonadon saqlanmadi (sanatoriya yoki uy egasi ID ni tekshiring)")
		return
	}
	propID, _ := res.LastInsertId()

	if err := replacePropertyAmenities(tx, propID, req.Amenities); err != nil {
		WriteError(w, http.StatusBadRequest, "Sharoitlarni saqlashda xatolik")
		return
	}

	if err := tx.Commit(); err != nil {
		WriteError(w, http.StatusInternalServerError, "Saqlashda xatolik")
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]any{"id": propID, "message": "Xonadon muvaffaqiyatli qo'shildi"})
}

func (h *PropertyHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri xonadon ID")
		return
	}

	if !h.canManageProperty(claims.UserID, claims.Role, id) {
		WriteError(w, http.StatusForbidden, "Faqat admin yoki xonadon egasi tahrirlay oladi")
		return
	}

	var req upsertPropertyReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.ExactAddress) == "" || req.PricePerDay <= 0 {
		WriteError(w, http.StatusBadRequest, "Sarlavha, aniq manzil va narx majburiy")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Tranzaksiya xatoligi")
		return
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
		UPDATE properties
		SET sanatorium_id = COALESCE(NULLIF(?, 0), sanatorium_id),
		    title = ?, description = ?, exact_address = ?, location_notes = ?,
		    latitude = ?, longitude = ?, distance_meters = ?, price_per_day = ?
		WHERE id = ?
	`, req.SanatoriumID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description),
		strings.TrimSpace(req.ExactAddress), strings.TrimSpace(req.LocationNotes),
		req.Latitude, req.Longitude, req.DistanceMeters, req.PricePerDay, id,
	)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Yangilashda xatolik")
		return
	}

	if req.Amenities != nil {
		if err := replacePropertyAmenities(tx, id, req.Amenities); err != nil {
			WriteError(w, http.StatusBadRequest, "Sharoitlarni yangilashda xatolik")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		WriteError(w, http.StatusInternalServerError, "Saqlashda xatolik")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "Xonadon yangilandi"})
}

type addRoomReq struct {
	Name        string `json:"name"`
	Capacity    int    `json:"capacity"`
	PricePerDay int    `json:"price_per_day"`
	Description string `json:"description"`
}

func (h *PropertyHandler) AddRoom(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	propID, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri xonadon ID")
		return
	}
	if !h.canManageProperty(claims.UserID, claims.Role, propID) {
		WriteError(w, http.StatusForbidden, "Faqat admin yoki xonadon egasi xona qo'sha oladi")
		return
	}

	var req addRoomReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}
	if strings.TrimSpace(req.Name) == "" || req.Capacity <= 0 || req.PricePerDay <= 0 {
		WriteError(w, http.StatusBadRequest, "Xona nomi, sig'imi va narxi majburiy")
		return
	}

	res, err := h.DB.Exec(
		`INSERT INTO rooms (property_id, name, capacity, price_per_day, description) VALUES (?, ?, ?, ?, ?)`,
		propID, strings.TrimSpace(req.Name), req.Capacity, req.PricePerDay, strings.TrimSpace(req.Description),
	)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Xona qo'shishda xatolik")
		return
	}
	roomID, _ := res.LastInsertId()
	WriteJSON(w, http.StatusCreated, models.Room{
		ID:          roomID,
		PropertyID:  propID,
		Name:        strings.TrimSpace(req.Name),
		Capacity:    req.Capacity,
		PricePerDay: req.PricePerDay,
		Description: strings.TrimSpace(req.Description),
	})
}

type adminPricingReq struct {
	PricePerDay int `json:"price_per_day"`
}

func (h *PropertyHandler) AdminUpdatePricing(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri xonadon ID")
		return
	}
	var req adminPricingReq
	if err := DecodeJSON(r, &req); err != nil || req.PricePerDay <= 0 {
		WriteError(w, http.StatusBadRequest, "Yaroqli kunlik narx kiriting")
		return
	}
	res, err := h.DB.Exec(`UPDATE properties SET price_per_day = ? WHERE id = ?`, req.PricePerDay, id)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Narxni yangilashda xatolik")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		WriteError(w, http.StatusNotFound, "Xonadon topilmadi")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"id": id, "price_per_day": req.PricePerDay})
}

type adminLocationReq struct {
	ExactAddress   string  `json:"exact_address"`
	LocationNotes  string  `json:"location_notes"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	DistanceMeters int     `json:"distance_meters"`
}

func (h *PropertyHandler) AdminUpdateLocation(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri xonadon ID")
		return
	}
	var req adminLocationReq
	if err := DecodeJSON(r, &req); err != nil || strings.TrimSpace(req.ExactAddress) == "" {
		WriteError(w, http.StatusBadRequest, "Aniq manzil majburiy")
		return
	}
	res, err := h.DB.Exec(`
		UPDATE properties
		SET exact_address = ?, location_notes = ?, latitude = ?, longitude = ?, distance_meters = ?
		WHERE id = ?
	`, strings.TrimSpace(req.ExactAddress), strings.TrimSpace(req.LocationNotes), req.Latitude, req.Longitude, req.DistanceMeters, id)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Lokatsiyani yangilashda xatolik")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		WriteError(w, http.StatusNotFound, "Xonadon topilmadi")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "Aniq lokatsiya yangilandi"})
}

func (h *PropertyHandler) canManageProperty(userID int64, role string, propID int64) bool {
	if role == models.RoleAdmin {
		return true
	}
	var hostID int64
	if err := h.DB.QueryRow(`SELECT host_id FROM properties WHERE id = ?`, propID).Scan(&hostID); err != nil {
		return false
	}
	return hostID == userID
}

func (h *PropertyHandler) fetchAmenities(propID int64) ([]models.Amenity, error) {
	rows, err := h.DB.Query(`
		SELECT a.id, a.name, a.icon, pa.details
		FROM property_amenities pa
		JOIN amenities a ON a.id = pa.amenity_id
		WHERE pa.property_id = ?
		ORDER BY a.id ASC
	`, propID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]models.Amenity, 0)
	for rows.Next() {
		var a models.Amenity
		if err := rows.Scan(&a.ID, &a.Name, &a.Icon, &a.Details); err != nil {
			return nil, err
		}
		res = append(res, a)
	}
	return res, nil
}

func (h *PropertyHandler) fetchRooms(propID int64) ([]models.Room, error) {
	rows, err := h.DB.Query(`
		SELECT id, property_id, name, capacity, price_per_day, description
		FROM rooms
		WHERE property_id = ?
		ORDER BY id ASC
	`, propID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]models.Room, 0)
	for rows.Next() {
		var rm models.Room
		if err := rows.Scan(&rm.ID, &rm.PropertyID, &rm.Name, &rm.Capacity, &rm.PricePerDay, &rm.Description); err != nil {
			return nil, err
		}
		res = append(res, rm)
	}
	return res, nil
}

func replacePropertyAmenities(tx *sql.Tx, propID int64, items []propertyAmenityInput) error {
	if _, err := tx.Exec(`DELETE FROM property_amenities WHERE property_id = ?`, propID); err != nil {
		return err
	}
	for _, it := range items {
		if it.AmenityID <= 0 {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO property_amenities (property_id, amenity_id, details) VALUES (?, ?, ?)`,
			propID, it.AmenityID, strings.TrimSpace(it.Details),
		); err != nil {
			return err
		}
	}
	return nil
}

func parseInt64CSV(raw string) []int64 {
	parts := strings.Split(raw, ",")
	var out []int64
	for _, p := range parts {
		if id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimRight(strings.Repeat("?,", n), ",")
}
