package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"shoira/internal/models"
)

type SanatoriumHandler struct {
	DB *sql.DB
}

func (h *SanatoriumHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, name, region, address, COALESCE(latitude, 0), COALESCE(longitude, 0) FROM sanatoriums ORDER BY id ASC`)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Sanatoriyalarni olishda xatolik")
		return
	}
	defer rows.Close()

	list := make([]models.Sanatorium, 0)
	for rows.Next() {
		var s models.Sanatorium
		if err := rows.Scan(&s.ID, &s.Name, &s.Region, &s.Address, &s.Latitude, &s.Longitude); err != nil {
			WriteError(w, http.StatusInternalServerError, "Ma'lumot o'qishda xatolik")
			return
		}
		list = append(list, s)
	}
	WriteJSON(w, http.StatusOK, list)
}

type createSanatoriumReq struct {
	Name      string  `json:"name"`
	Region    string  `json:"region"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (h *SanatoriumHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createSanatoriumReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Noto'g'ri JSON ma'lumot")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Region = strings.TrimSpace(req.Region)
	req.Address = strings.TrimSpace(req.Address)
	if req.Name == "" || req.Region == "" || req.Address == "" {
		WriteError(w, http.StatusBadRequest, "Nom, hudud va manzil majburiy")
		return
	}
	res, err := h.DB.Exec(
		`INSERT INTO sanatoriums (name, region, address, latitude, longitude) VALUES (?, ?, ?, ?, ?)`,
		req.Name, req.Region, req.Address, req.Latitude, req.Longitude,
	)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Sanatoriya qo'shishda xatolik")
		return
	}
	id, _ := res.LastInsertId()
	WriteJSON(w, http.StatusCreated, models.Sanatorium{
		ID:        id,
		Name:      req.Name,
		Region:    req.Region,
		Address:   req.Address,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
}
