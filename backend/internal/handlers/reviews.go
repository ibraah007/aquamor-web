package handlers

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"aquamor-backend/backend/internal/db"
	"aquamor-backend/backend/internal/models"
)

const (
	maxReviewBody      = 16 << 10 // 16 KB
	defaultReviewLimit = 100
	maxReviewLimit     = 500
)

// requireAdmin checks the ADMIN_TOKEN bearer header used by the private admin
// page. It writes the error response itself and reports whether the request may
// continue.
func requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	token := os.Getenv("ADMIN_TOKEN")
	if token == "" {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": "ADMIN_TOKEN is not configured; admin data is not exposed"})
		return false
	}
	provided, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return false
	}
	return true
}

// GetReviews returns approved customer reviews. Pending and rejected reviews
// are never exposed here.
func GetReviews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		return
	}

	reviews, err := listReviews(`SELECT id, customer_name, rating, comment, status, created_at FROM reviews WHERE status = 'approved' ORDER BY created_at DESC, id DESC LIMIT 50`)
	if err != nil {
		log.Printf("get reviews: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to fetch reviews"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(reviews)
}

// CreateReview accepts a review from the public form and saves it as pending.
// It is rate limited by the caller because it is a public write endpoint.
func CreateReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxReviewBody)
	decoder := json.NewDecoder(r.Body)
	var req models.ReviewRequest
	if err := decoder.Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			json.NewEncoder(w).Encode(map[string]string{"error": "Request body is too large"})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		return
	}
	// Reject a second JSON value or any trailing content after the review.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		return
	}

	// Honeypot: bots fill every field they can see. Accept the request so the
	// bot does not learn that it failed, but save nothing.
	if strings.TrimSpace(req.Website) != "" {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "Thank you. Your review will appear once it has been checked."})
		return
	}

	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.Comment = strings.TrimSpace(req.Comment)
	if err := validateReview(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	result, err := db.DB.Exec(`INSERT INTO reviews (customer_name, rating, comment, status) VALUES (?, ?, ?, 'pending')`,
		req.CustomerName, req.Rating, req.Comment)
	if err != nil {
		log.Printf("create review: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save review"})
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("create review: last insert id: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save review"})
		return
	}

	review, err := reviewByID(id)
	if err != nil {
		log.Printf("create review: read back: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save review"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Thank you. Your review will appear once it has been checked.",
		"review":  review,
	})
}

// GetAllReviews returns every review, pending first, for the admin page.
func GetAllReviews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		return
	}
	if !requireAdmin(w, r) {
		return
	}

	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if status != "" && status != "pending" && status != "approved" && status != "rejected" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Status must be pending, approved or rejected"})
		return
	}
	limit, offset, err := reviewPageParams(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	query := `SELECT id, customer_name, rating, comment, status, created_at FROM reviews`
	args := make([]interface{}, 0, 3)
	if status != "" {
		query += ` WHERE status = ?`
		args = append(args, status)
	}
	query += ` ORDER BY CASE status WHEN 'pending' THEN 0 ELSE 1 END, created_at DESC, id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	reviews, err := listReviews(query, args...)
	if err != nil {
		log.Printf("get all reviews: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to fetch reviews"})
		return
	}

	w.Header().Set("X-Review-Limit", strconv.Itoa(limit))
	w.Header().Set("X-Review-Offset", strconv.Itoa(offset))
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(reviews)
}

// reviewPageParams reads the bounded limit and offset used by the admin review
// list. The admin page fetches another page (offset) to reach older reviews.
func reviewPageParams(r *http.Request) (int, int, error) {
	limit := defaultReviewLimit
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxReviewLimit {
			return 0, 0, errors.New("limit must be between 1 and 500")
		}
		limit = n
	}
	offset := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("offset")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return 0, 0, errors.New("offset must be zero or greater")
		}
		offset = n
	}
	return limit, offset, nil
}

// UpdateReviewStatus approves or rejects a review. The admin page sends
// {"status":"approved"} or {"status":"rejected"}.
func UpdateReviewStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	if r.Method != http.MethodPatch {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		return
	}
	if !requireAdmin(w, r) {
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid review id"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxReviewBody)
	decoder := json.NewDecoder(r.Body)
	var req struct {
		Status string `json:"status"`
	}
	if err := decoder.Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			json.NewEncoder(w).Encode(map[string]string{"error": "Request body is too large"})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		return
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != "approved" && status != "rejected" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Status must be approved or rejected"})
		return
	}

	result, err := db.DB.Exec(`UPDATE reviews SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		log.Printf("update review %d: %v", id, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to update review"})
		return
	}
	changed, err := result.RowsAffected()
	if err != nil {
		log.Printf("update review %d: rows affected: %v", id, err)
	}
	if changed == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Review not found"})
		return
	}

	review, err := reviewByID(id)
	if err != nil {
		log.Printf("update review %d: read back: %v", id, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to update review"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(review)
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

// listReviews runs a review query and returns every row. A scan or iteration
// failure fails the whole request, so callers never return a partial list as if
// it were complete.
func listReviews(query string, args ...interface{}) ([]models.Review, error) {
	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]models.Review, 0)
	for rows.Next() {
		review, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, review)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return reviews, nil
}

func scanReview(row rowScanner) (models.Review, error) {
	var (
		review models.Review
		status sql.NullString
	)
	if err := row.Scan(&review.ID, &review.CustomerName, &review.Rating, &review.Comment, &status, &review.CreatedAt); err != nil {
		return models.Review{}, err
	}
	review.Status = status.String
	return review, nil
}

func reviewByID(id int64) (models.Review, error) {
	return scanReview(db.DB.QueryRow(`SELECT id, customer_name, rating, comment, status, created_at FROM reviews WHERE id = ?`, id))
}

func validateReview(req models.ReviewRequest) error {
	if n := utf8.RuneCountInString(req.CustomerName); n < 2 || n > 60 {
		return errors.New("Your name must be between 2 and 60 characters")
	}
	if req.Rating < 1 || req.Rating > 5 {
		return errors.New("Please choose a rating from 1 to 5 stars")
	}
	if n := utf8.RuneCountInString(req.Comment); n < 5 || n > 600 {
		return errors.New("Your review must be between 5 and 600 characters")
	}
	return nil
}
