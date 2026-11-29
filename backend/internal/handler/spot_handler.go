package handler

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"travel-itinerary-d1/backend/internal/model"
)

type SpotHandler struct {
	db *gorm.DB
}

type createSpotRequest struct {
	ItineraryID uint   `json:"itinerary_id"`
	Name        string `json:"name"`
	Location    string `json:"location"`
	DayNumber   int    `json:"day_number"`
	Notes       string `json:"notes"`
}

type updateSpotRequest struct {
	ItineraryID *uint   `json:"itinerary_id"`
	Name        *string `json:"name"`
	Location    *string `json:"location"`
	DayNumber   *int    `json:"day_number"`
	Notes       *string `json:"notes"`
}

func NewSpotHandler(db *gorm.DB) *SpotHandler {
	return &SpotHandler{db: db}
}

// Memeriksa apakah itinerary tersedia di database.
func (h *SpotHandler) itineraryExists(itineraryID uint) (bool, error) {
	var itinerary model.Itinerary

	err := h.db.First(&itinerary, itineraryID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// Validasi input saat membuat Spot.
func (h *SpotHandler) validateCreateInput(req createSpotRequest) map[string]string {
	errs := make(map[string]string)

	if req.ItineraryID == 0 {
		errs["itinerary_id"] = "itinerary_id wajib diisi"
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		errs["name"] = "Nama destinasi wajib diisi"
	} else if len(name) > 150 {
		errs["name"] = "Nama destinasi maksimal 150 karakter"
	}

	if len(strings.TrimSpace(req.Location)) > 200 {
		errs["location"] = "Lokasi maksimal 200 karakter"
	}

	if req.DayNumber < 1 {
		errs["day_number"] = "day_number minimal 1"
	}

	return errs
}

// GET /api/spots
// Mendukung Preload Itinerary, Pagination, Search, dan Filter.
func (h *SpotHandler) GetAll(c fiber.Ctx) error {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Parameter page harus berupa angka minimal 1",
		})
	}

	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit < 1 || limit > 100 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Parameter limit harus antara 1 sampai 100",
		})
	}

	offset := (page - 1) * limit

	query := h.db.Model(&model.Spot{}).Preload("Itinerary")

	// Filter berdasarkan itinerary_id.
	if itineraryIDParam := strings.TrimSpace(c.Query("itinerary_id")); itineraryIDParam != "" {
		itineraryID, err := strconv.ParseUint(itineraryIDParam, 10, 64)
		if err != nil || itineraryID == 0 {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "Parameter itinerary_id tidak valid",
			})
		}

		query = query.Where("itinerary_id = ?", uint(itineraryID))
	}

	// Filter berdasarkan hari kunjungan.
	if dayParam := strings.TrimSpace(c.Query("day_number")); dayParam != "" {
		dayNumber, err := strconv.Atoi(dayParam)
		if err != nil || dayNumber < 1 {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "Parameter day_number tidak valid",
			})
		}

		query = query.Where("day_number = ?", dayNumber)
	}

	// Search berdasarkan nama atau lokasi.
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		pattern := "%" + search + "%"
		query = query.Where(
			"name LIKE ? OR location LIKE ?",
			pattern,
			pattern,
		)
	}

	// Menghitung total data sebelum pagination.
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghitung total data spots",
		})
	}

	var spots []model.Spot

	if err := query.
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&spots).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data spots",
		})
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Data spots berhasil diambil",
		"data":    spots,
		"meta": fiber.Map{
			"page":        page,
			"limit":       limit,
			"total_data":  total,
			"total_pages": totalPages,
		},
	})
}

// GET /api/spots/:id
func (h *SpotHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "ID spot tidak valid",
		})
	}

	var spot model.Spot

	if err := h.db.Preload("Itinerary").First(&spot, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "Spot tidak ditemukan",
			})
		}

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil detail spot",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Detail spot berhasil diambil",
		"data":    spot,
	})
}

// POST /api/spots
func (h *SpotHandler) Create(c fiber.Ctx) error {
	var req createSpotRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format JSON tidak valid",
		})
	}

	// Validasi input.
	if errs := h.validateCreateInput(req); len(errs) > 0 {
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "Validasi input gagal",
			"errors":  errs,
		})
	}

	// Memastikan itinerary yang dipilih benar-benar tersedia.
	exists, err := h.itineraryExists(req.ItineraryID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memeriksa data itinerary",
		})
	}

	if !exists {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Itinerary dengan itinerary_id tersebut tidak ditemukan",
		})
	}

	spot := model.Spot{
		ItineraryID: req.ItineraryID,
		Name:        strings.TrimSpace(req.Name),
		Location:    strings.TrimSpace(req.Location),
		DayNumber:   req.DayNumber,
		Notes:       strings.TrimSpace(req.Notes),
	}

	if err := h.db.Create(&spot).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menyimpan spot",
		})
	}

	// Mengambil kembali data beserta relasi Itinerary.
	_ = h.db.Preload("Itinerary").First(&spot, spot.ID).Error

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Spot berhasil dibuat",
		"data":    spot,
	})
}

// PUT /api/spots/:id
func (h *SpotHandler) Update(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "ID spot tidak valid",
		})
	}

	var spot model.Spot

	if err := h.db.First(&spot, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "Spot tidak ditemukan",
			})
		}

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data spot",
		})
	}

	var req updateSpotRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format JSON tidak valid",
		})
	}

	errs := make(map[string]string)

	// Memperbarui itinerary jika dikirim.
	if req.ItineraryID != nil {
		if *req.ItineraryID == 0 {
			errs["itinerary_id"] = "itinerary_id harus lebih dari 0"
		} else {
			exists, err := h.itineraryExists(*req.ItineraryID)
			if err != nil {
				return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
					"success": false,
					"message": "Gagal memeriksa data itinerary",
				})
			}

			if !exists {
				return c.Status(http.StatusNotFound).JSON(fiber.Map{
					"success": false,
					"message": "Itinerary tidak ditemukan",
				})
			}

			spot.ItineraryID = *req.ItineraryID
		}
	}

	// Memperbarui nama destinasi.
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)

		if name == "" {
			errs["name"] = "Nama destinasi tidak boleh kosong"
		} else if len(name) > 150 {
			errs["name"] = "Nama destinasi maksimal 150 karakter"
		} else {
			spot.Name = name
		}
	}

	// Memperbarui lokasi.
	if req.Location != nil {
		location := strings.TrimSpace(*req.Location)

		if len(location) > 200 {
			errs["location"] = "Lokasi maksimal 200 karakter"
		} else {
			spot.Location = location
		}
	}

	// Memperbarui hari kunjungan.
	if req.DayNumber != nil {
		if *req.DayNumber < 1 {
			errs["day_number"] = "day_number minimal 1"
		} else {
			spot.DayNumber = *req.DayNumber
		}
	}

	// Memperbarui catatan.
	if req.Notes != nil {
		spot.Notes = strings.TrimSpace(*req.Notes)
	}

	if len(errs) > 0 {
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "Validasi input gagal",
			"errors":  errs,
		})
	}

	if err := h.db.Save(&spot).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memperbarui spot",
		})
	}

	_ = h.db.Preload("Itinerary").First(&spot, spot.ID).Error

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Spot berhasil diperbarui",
		"data":    spot,
	})
}

// DELETE /api/spots/:id
func (h *SpotHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "ID spot tidak valid",
		})
	}

	var spot model.Spot

	if err := h.db.First(&spot, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "Spot tidak ditemukan",
			})
		}

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memeriksa data spot",
		})
	}

	if err := h.db.Delete(&spot).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghapus spot",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Spot berhasil dihapus",
	})
}
