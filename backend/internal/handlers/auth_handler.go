package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"shoira/internal/auth"
	"shoira/internal/models"
)

type AuthHandler struct {
	DB        *sql.DB
	JWTSecret string
}

type registerReq struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Age      int    `json:"age"`
}

type loginReq struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Role == "" {
		req.Role = models.RoleGuest
	}
	// Public registration allows only guest or host.
	if req.Role != models.RoleGuest && req.Role != models.RoleHost {
		WriteError(w, http.StatusBadRequest, "Ro'yxatdan o'tishda faqat 'guest' yoki 'host' rolini tanlash mumkin")
		return
	}
	h.createUserAndRespond(w, req, true)
}

func (h *AuthHandler) AdminCreateUser(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}
	req.FullName = strings.TrimSpace(req.FullName)
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Role != models.RoleAdmin && req.Role != models.RoleHost && req.Role != models.RoleGuest {
		WriteError(w, http.StatusBadRequest, "Rol 'admin', 'host' yoki 'guest' bo'lishi kerak")
		return
	}
	h.createUserAndRespond(w, req, false)
}

func (h *AuthHandler) createUserAndRespond(w http.ResponseWriter, req registerReq, issueToken bool) {
	if req.FullName == "" || req.Phone == "" {
		WriteError(w, http.StatusBadRequest, "Ism-familiya va telefon raqami majburiy")
		return
	}
	if req.Age <= 0 || req.Age >= 120 {
		WriteError(w, http.StatusBadRequest, "Yosh 1 dan 119 gacha bo'lishi kerak")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.DB.Exec(
		`INSERT INTO users (full_name, phone, password_hash, role, age) VALUES (?, ?, ?, ?, ?)`,
		req.FullName, req.Phone, hash, req.Role, req.Age,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			WriteError(w, http.StatusConflict, "Bu telefon raqami allaqachon ro'yxatdan o'tgan")
			return
		}
		WriteError(w, http.StatusInternalServerError, "Foydalanuvchini saqlashda xatolik")
		return
	}
	id, _ := res.LastInsertId()
	user := models.User{
		ID:       id,
		FullName: req.FullName,
		Phone:    req.Phone,
		Role:     req.Role,
		Age:      req.Age,
	}

	if !issueToken {
		WriteJSON(w, http.StatusCreated, user)
		return
	}
	token, err := auth.GenerateToken(h.JWTSecret, user.ID, user.Role, user.Age, 7*24*time.Hour)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Token yaratishda xatolik")
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}

	var u models.User
	err := h.DB.QueryRow(
		`SELECT id, full_name, phone, password_hash, role, age, created_at FROM users WHERE phone = ?`,
		strings.TrimSpace(req.Phone),
	).Scan(&u.ID, &u.FullName, &u.Phone, &u.PasswordHash, &u.Role, &u.Age, &u.CreatedAt)
	if err == sql.ErrNoRows || !auth.VerifyPassword(req.Password, u.PasswordHash) {
		WriteError(w, http.StatusUnauthorized, "Telefon raqam yoki parol noto'g'ri")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Tizim xatoligi")
		return
	}

	token, err := auth.GenerateToken(h.JWTSecret, u.ID, u.Role, u.Age, 7*24*time.Hour)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Token yaratishda xatolik")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  u,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	var u models.User
	err := h.DB.QueryRow(
		`SELECT id, full_name, phone, role, age, created_at FROM users WHERE id = ?`,
		claims.UserID,
	).Scan(&u.ID, &u.FullName, &u.Phone, &u.Role, &u.Age, &u.CreatedAt)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}
	WriteJSON(w, http.StatusOK, u)
}

func (h *AuthHandler) AdminListUsers(w http.ResponseWriter, r *http.Request) {
	roleFilter := strings.TrimSpace(r.URL.Query().Get("role"))
	query := `SELECT id, full_name, phone, role, age, created_at FROM users`
	var args []any
	if roleFilter != "" {
		query += ` WHERE role = ?`
		args = append(args, roleFilter)
	}
	query += ` ORDER BY id DESC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Foydalanuvchilarni olishda xatolik")
		return
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.FullName, &u.Phone, &u.Role, &u.Age, &u.CreatedAt); err != nil {
			WriteError(w, http.StatusInternalServerError, "Ma'lumotni o'qishda xatolik")
			return
		}
		users = append(users, u)
	}
	WriteJSON(w, http.StatusOK, users)
}
