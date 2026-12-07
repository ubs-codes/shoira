package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"shoira/internal/models"
)

type BookingHandler struct {
	DB *sql.DB
}

// ValidateDateRange ensures YYYY-MM-DD format and endDate >= startDate.
func ValidateDateRange(startStr, endStr string) (string, string, error) {
	s := strings.TrimSpace(startStr)
	e := strings.TrimSpace(endStr)
	start, err := time.Parse("2006-01-02", s)
	if err != nil {
		return "", "", errors.New("boshlanish sanasi YYYY-MM-DD formatida bo'lishi kerak")
	}
	end, err := time.Parse("2006-01-02", e)
	if err != nil {
		return "", "", errors.New("tugash sanasi YYYY-MM-DD formatida bo'lishi kerak")
	}
	if end.Before(start) {
		return "", "", errors.New("tugash sanasi boshlanish sanasidan oldin bo'lishi mumkin emas")
	}
	return s, e, nil
}

func (h *BookingHandler) GetAvailability(w http.ResponseWriter, r *http.Request) {
	propID, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri xonadon ID")
		return
	}

	rows, err := h.DB.Query(`
		SELECT id, room_id, start_date, end_date, status
		FROM bookings
		WHERE property_id = ? AND status IN ('pending', 'confirmed')
		ORDER BY start_date ASC
	`, propID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Band kunlarni olishda xatolik")
		return
	}
	defer rows.Close()

	ranges := make([]models.DateRange, 0)
	for rows.Next() {
		var dr models.DateRange
		var roomID sql.NullInt64
		if err := rows.Scan(&dr.BookingID, &roomID, &dr.StartDate, &dr.EndDate, &dr.Status); err != nil {
			WriteError(w, http.StatusInternalServerError, "Ma'lumotni o'qishda xatolik")
			return
		}
		if roomID.Valid {
			v := roomID.Int64
			dr.RoomID = &v
		}
		ranges = append(ranges, dr)
	}
	WriteJSON(w, http.StatusOK, ranges)
}

type createBookingReq struct {
	PropertyID int64  `json:"property_id"`
	RoomID     *int64 `json:"room_id"`
	GuestID    int64  `json:"guest_id"` // Admin boshqa mijoz uchun kun belgilaganda
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	AdminNote  string `json:"admin_note"`
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	var req createBookingReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}
	if req.PropertyID <= 0 {
		WriteError(w, http.StatusBadRequest, "Xonadon ID majburiy")
		return
	}
	startDate, endDate, err := ValidateDateRange(req.StartDate, req.EndDate)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	guestID := claims.UserID
	var assignedByAdmin sql.NullInt64
	status := "pending"
	if claims.Role == models.RoleAdmin {
		if req.GuestID > 0 {
			guestID = req.GuestID
		}
		assignedByAdmin = sql.NullInt64{Int64: claims.UserID, Valid: true}
		status = "confirmed"
	}

	conflict, err := h.hasDateConflict(req.PropertyID, req.RoomID, startDate, endDate, 0)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Kunlarni tekshirishda xatolik")
		return
	}
	if conflict {
		WriteError(w, http.StatusConflict, "Tanlangan kunlar allaqachon band qilingan")
		return
	}

	var roomVal any = nil
	if req.RoomID != nil && *req.RoomID > 0 {
		roomVal = *req.RoomID
	}

	res, err := h.DB.Exec(`
		INSERT INTO bookings (property_id, room_id, guest_id, assigned_by_admin_id, start_date, end_date, status, admin_note)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, req.PropertyID, roomVal, guestID, assignedByAdmin, startDate, endDate, status, strings.TrimSpace(req.AdminNote))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Band qilish saqlanmadi (xonadon yoki mijoz ID ni tekshiring)")
		return
	}
	id, _ := res.LastInsertId()
	WriteJSON(w, http.StatusCreated, map[string]any{
		"id":         id,
		"start_date": startDate,
		"end_date":   endDate,
		"status":     status,
	})
}

type updateDatesReq struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

func (h *BookingHandler) UpdateDates(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	bookingID, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri booking ID")
		return
	}

	var req updateDatesReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}
	startDate, endDate, err := ValidateDateRange(req.StartDate, req.EndDate)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var propID, guestID int64
	var roomNull sql.NullInt64
	var status string
	err = h.DB.QueryRow(`SELECT property_id, room_id, guest_id, status FROM bookings WHERE id = ?`, bookingID).Scan(&propID, &roomNull, &guestID, &status)
	if err == sql.ErrNoRows {
		WriteError(w, http.StatusNotFound, "Band qilish topilmadi")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Band qilishni olishda xatolik")
		return
	}
	if claims.Role != models.RoleAdmin && guestID != claims.UserID {
		WriteError(w, http.StatusForbidden, "Faqat o'zingizning kunlaringizni yoki admin o'zgartira oladi")
		return
	}
	if status == "cancelled" || status == "completed" {
		WriteError(w, http.StatusBadRequest, "Bekor qilingan yoki yakunlangan bandlov kunlarini o'zgartirib bo'lmaydi")
		return
	}

	var roomID *int64
	if roomNull.Valid {
		v := roomNull.Int64
		roomID = &v
	}
	conflict, err := h.hasDateConflict(propID, roomID, startDate, endDate, bookingID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Kunlarni tekshirishda xatolik")
		return
	}
	if conflict {
		WriteError(w, http.StatusConflict, "Yangi tanlangan kunlar band qilingan")
		return
	}

	_, err = h.DB.Exec(`
		UPDATE bookings SET start_date = ?, end_date = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?
	`, startDate, endDate, bookingID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Kunlarni yangilashda xatolik")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"id":         bookingID,
		"start_date": startDate,
		"end_date":   endDate,
	})
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	bookingID, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri booking ID")
		return
	}

	var guestID int64
	var status string
	err = h.DB.QueryRow(`SELECT guest_id, status FROM bookings WHERE id = ?`, bookingID).Scan(&guestID, &status)
	if err == sql.ErrNoRows {
		WriteError(w, http.StatusNotFound, "Band qilish topilmadi")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Band qilishni olishda xatolik")
		return
	}
	if claims.Role != models.RoleAdmin && guestID != claims.UserID {
		WriteError(w, http.StatusForbidden, "Faqat o'zingizning bandlovingizni yoki admin bekor qila oladi")
		return
	}
	if status == "cancelled" || status == "completed" {
		WriteError(w, http.StatusBadRequest, "Bu bandlov allaqachon bekor qilingan yoki yakunlangan")
		return
	}

	if _, err := h.DB.Exec(
		`UPDATE bookings SET status = 'cancelled', updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		bookingID,
	); err != nil {
		WriteError(w, http.StatusInternalServerError, "Band qilishni bekor qilishda xatolik")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"id":      bookingID,
		"status":  "cancelled",
		"message": "Band qilish bekor qilindi",
	})
}

type adminConnectReq struct {
	Status    string `json:"status"`
	AdminNote string `json:"admin_note"`
}

func (h *BookingHandler) AdminConnect(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	bookingID, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri booking ID")
		return
	}
	var req adminConnectReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}
	if req.Status == "" {
		req.Status = "confirmed"
	}
	if req.Status != "pending" && req.Status != "confirmed" && req.Status != "cancelled" && req.Status != "completed" {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri holat (status)")
		return
	}

	res, err := h.DB.Exec(`
		UPDATE bookings
		SET assigned_by_admin_id = ?, status = ?, admin_note = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, claims.UserID, req.Status, strings.TrimSpace(req.AdminNote), bookingID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Aloqani tasdiqlashda xatolik")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		WriteError(w, http.StatusNotFound, "Band qilish topilmadi")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "Xonadon egasi va mijoz aloqasi yangilandi"})
}

func (h *BookingHandler) MyBookings(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)

	baseQuery := `
		SELECT b.id, b.property_id, p.title, b.room_id, COALESCE(rm.name, ''),
		       b.guest_id, g.full_name, g.phone,
		       h.full_name, h.phone,
		       b.assigned_by_admin_id, b.start_date, b.end_date, b.status, b.admin_note,
		       b.created_at, b.updated_at
		FROM bookings b
		JOIN properties p ON p.id = b.property_id
		JOIN users g ON g.id = b.guest_id
		JOIN users h ON h.id = p.host_id
		LEFT JOIN rooms rm ON rm.id = b.room_id
	`
	var rows *sql.Rows
	var err error
	switch claims.Role {
	case models.RoleAdmin:
		rows, err = h.DB.Query(baseQuery + ` ORDER BY b.id DESC`)
	case models.RoleHost:
		rows, err = h.DB.Query(baseQuery+` WHERE p.host_id = ? ORDER BY b.id DESC`, claims.UserID)
	default:
		rows, err = h.DB.Query(baseQuery+` WHERE b.guest_id = ? ORDER BY b.id DESC`, claims.UserID)
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Bandlovlarni olishda xatolik")
		return
	}
	defer rows.Close()

	list := make([]models.Booking, 0)
	for rows.Next() {
		var b models.Booking
		var roomNull, adminNull sql.NullInt64
		if err := rows.Scan(
			&b.ID, &b.PropertyID, &b.PropertyTitle, &roomNull, &b.RoomName,
			&b.GuestID, &b.GuestName, &b.GuestPhone,
			&b.HostName, &b.HostPhone,
			&adminNull, &b.StartDate, &b.EndDate, &b.Status, &b.AdminNote,
			&b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			WriteError(w, http.StatusInternalServerError, "Ma'lumotni o'qishda xatolik")
			return
		}
		if roomNull.Valid {
			v := roomNull.Int64
			b.RoomID = &v
		}
		if adminNull.Valid {
			v := adminNull.Int64
			b.AssignedByAdminID = &v
		}
		list = append(list, b)
	}
	WriteJSON(w, http.StatusOK, list)
}

func (h *BookingHandler) hasDateConflict(propID int64, roomID *int64, startDate, endDate string, excludeID int64) (bool, error) {
	var count int
	var err error
	if roomID != nil && *roomID > 0 {
		err = h.DB.QueryRow(`
			SELECT COUNT(*)
			FROM bookings
			WHERE property_id = ?
			  AND id != ?
			  AND status IN ('pending', 'confirmed')
			  AND (room_id IS NULL OR room_id = ?)
			  AND start_date <= ? AND end_date >= ?
		`, propID, excludeID, *roomID, endDate, startDate).Scan(&count)
	} else {
		err = h.DB.QueryRow(`
			SELECT COUNT(*)
			FROM bookings
			WHERE property_id = ?
			  AND id != ?
			  AND status IN ('pending', 'confirmed')
			  AND start_date <= ? AND end_date >= ?
		`, propID, excludeID, endDate, startDate).Scan(&count)
	}
	return count > 0, err
}
