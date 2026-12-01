package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"aquamor-backend/backend/internal/models"
)

func validReview() models.ReviewRequest {
	return models.ReviewRequest{
		CustomerName: "Amina Wanjiku",
		Rating:       5,
		Comment:      "Quick delivery and the water is always clean.",
	}
}

func postReview(t *testing.T, req models.ReviewRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal review: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/reviews", strings.NewReader(string(body)))
	recorder := httptest.NewRecorder()
	CreateReview(recorder, request)
	return recorder
}

func createdReview(t *testing.T, recorder *httptest.ResponseRecorder) models.Review {
	t.Helper()
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	var response struct {
		Review models.Review `json:"review"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, recorder.Body.String())
	}
	return response.Review
}

func listPublicReviews(t *testing.T) []models.Review {
	t.Helper()
	recorder := httptest.NewRecorder()
	GetReviews(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/reviews", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public reviews status = %d, want 200; body: %s", recorder.Code, recorder.Body.String())
	}
	var reviews []models.Review
	if err := json.Unmarshal(recorder.Body.Bytes(), &reviews); err != nil {
		t.Fatalf("decode public reviews: %v; body: %s", err, recorder.Body.String())
	}
	return reviews
}

func listAdminReviews(t *testing.T, token string) []models.Review {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/reviews/all", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	GetAllReviews(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("admin reviews status = %d, want 200; body: %s", recorder.Code, recorder.Body.String())
	}
	var reviews []models.Review
	if err := json.Unmarshal(recorder.Body.Bytes(), &reviews); err != nil {
		t.Fatalf("decode admin reviews: %v; body: %s", err, recorder.Body.String())
	}
	return reviews
}

func findReview(reviews []models.Review, id int) (models.Review, bool) {
	for _, review := range reviews {
		if review.ID == id {
			return review, true
		}
	}
	return models.Review{}, false
}

func setReviewStatus(t *testing.T, token string, id int, status string) *httptest.ResponseRecorder {
	t.Helper()
	body := []byte(`{"status":"` + status + `"}`)
	request := httptest.NewRequest(http.MethodPatch, "/api/v1/reviews/"+strconv.Itoa(id), strings.NewReader(string(body)))
	request.SetPathValue("id", strconv.Itoa(id))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	UpdateReviewStatus(recorder, request)
	return recorder
}

func TestReviewApprovalFlow(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "correct-token")

	review := createdReview(t, postReview(t, validReview()))
	if review.ID < 1 {
		t.Fatalf("created review id = %d, want a positive id", review.ID)
	}
	if review.Status != "pending" {
		t.Fatalf("created review status = %q, want pending", review.Status)
	}

	if _, ok := findReview(listPublicReviews(t), review.ID); ok {
		t.Fatal("a pending review must not be visible on the public endpoint")
	}
	if found, ok := findReview(listAdminReviews(t, "correct-token"), review.ID); !ok || found.Status != "pending" {
		t.Fatalf("admin list should contain pending review %d as pending", review.ID)
	}

	approve := setReviewStatus(t, "correct-token", review.ID, "approved")
	if approve.Code != http.StatusOK {
		t.Fatalf("approve status = %d, want 200; body: %s", approve.Code, approve.Body.String())
	}
	var approved models.Review
	if err := json.Unmarshal(approve.Body.Bytes(), &approved); err != nil {
		t.Fatalf("decode approved review: %v", err)
	}
	if approved.Status != "approved" {
		t.Fatalf("approved status = %q, want approved", approved.Status)
	}
	if _, ok := findReview(listPublicReviews(t), review.ID); !ok {
		t.Fatal("an approved review should be visible on the public endpoint")
	}

	reject := setReviewStatus(t, "correct-token", review.ID, "rejected")
	if reject.Code != http.StatusOK {
		t.Fatalf("reject status = %d, want 200; body: %s", reject.Code, reject.Body.String())
	}
	if _, ok := findReview(listPublicReviews(t), review.ID); ok {
		t.Fatal("a rejected review must not be visible on the public endpoint")
	}
}

func TestCreateReviewValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*models.ReviewRequest)
	}{
		{"short name", func(r *models.ReviewRequest) { r.CustomerName = "A" }},
		{"long name", func(r *models.ReviewRequest) { r.CustomerName = strings.Repeat("a", 61) }},
		{"rating too low", func(r *models.ReviewRequest) { r.Rating = 0 }},
		{"rating too high", func(r *models.ReviewRequest) { r.Rating = 6 }},
		{"short comment", func(r *models.ReviewRequest) { r.Comment = "good" }},
		{"long comment", func(r *models.ReviewRequest) { r.Comment = strings.Repeat("a", 601) }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := validReview()
			test.mutate(&req)
			recorder := postReview(t, req)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body: %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestCreateReviewHoneypot(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "correct-token")

	before := len(listAdminReviews(t, "correct-token"))
	req := validReview()
	req.Website = "https://spam.example"
	recorder := postReview(t, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", recorder.Code, recorder.Body.String())
	}
	if after := len(listAdminReviews(t, "correct-token")); after != before {
		t.Fatalf("review count changed from %d to %d; the honeypot should not save", before, after)
	}
}

func listAdminReviewsQuery(t *testing.T, token, query string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/reviews/all"+query, nil)
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	GetAllReviews(recorder, request)
	return recorder
}

func TestAdminReviewPaginationAndFilter(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "correct-token")

	ids := make([]int, 0, 3)
	for i := 0; i < 3; i++ {
		review := createdReview(t, postReview(t, validReview()))
		response := setReviewStatus(t, "correct-token", review.ID, "approved")
		if response.Code != http.StatusOK {
			t.Fatalf("approve review %d: status = %d; body: %s", review.ID, response.Code, response.Body.String())
		}
		ids = append(ids, review.ID)
	}

	page := func(query string) []models.Review {
		t.Helper()
		recorder := listAdminReviewsQuery(t, "correct-token", query)
		if recorder.Code != http.StatusOK {
			t.Fatalf("query %q: status = %d; body: %s", query, recorder.Code, recorder.Body.String())
		}
		var reviews []models.Review
		if err := json.Unmarshal(recorder.Body.Bytes(), &reviews); err != nil {
			t.Fatalf("decode %q: %v", query, err)
		}
		return reviews
	}

	firstPage := page("?status=approved&limit=2&offset=0")
	secondPage := page("?status=approved&limit=2&offset=2")
	if len(firstPage) != 2 || len(secondPage) != 1 {
		t.Fatalf("paged sizes = %d and %d, want 2 and 1", len(firstPage), len(secondPage))
	}
	seen := map[int]bool{}
	for _, review := range append(firstPage, secondPage...) {
		if seen[review.ID] {
			t.Fatalf("review %d appeared on both pages", review.ID)
		}
		seen[review.ID] = true
		if review.Status != "approved" {
			t.Fatalf("review %d status = %q, want approved", review.ID, review.Status)
		}
	}
	for _, id := range ids {
		if !seen[id] {
			t.Fatalf("review %d was not reachable through pagination", id)
		}
	}

	for _, query := range []string{"?limit=0", "?limit=501", "?offset=-1", "?status=spam"} {
		if recorder := listAdminReviewsQuery(t, "correct-token", query); recorder.Code != http.StatusBadRequest {
			t.Errorf("query %q: status = %d, want 400", query, recorder.Code)
		}
	}
}

func TestReviewAdminAuthentication(t *testing.T) {
	t.Run("token not configured", func(t *testing.T) {
		t.Setenv("ADMIN_TOKEN", "")
		recorder := httptest.NewRecorder()
		GetAllReviews(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/reviews/all", nil))
		if recorder.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503; body: %s", recorder.Code, recorder.Body.String())
		}
	})

	t.Run("missing and wrong token", func(t *testing.T) {
		t.Setenv("ADMIN_TOKEN", "correct-token")
		for _, header := range []string{"", "Bearer wrong-token"} {
			request := httptest.NewRequest(http.MethodGet, "/api/v1/reviews/all", nil)
			if header != "" {
				request.Header.Set("Authorization", header)
			}
			recorder := httptest.NewRecorder()
			GetAllReviews(recorder, request)
			if recorder.Code != http.StatusUnauthorized {
				t.Errorf("Authorization %q: status = %d, want 401", header, recorder.Code)
			}
		}

		if recorder := setReviewStatus(t, "wrong-token", 1, "approved"); recorder.Code != http.StatusUnauthorized {
			t.Errorf("PATCH with wrong token: status = %d, want 401", recorder.Code)
		}
	})

	t.Run("unknown review and bad status", func(t *testing.T) {
		t.Setenv("ADMIN_TOKEN", "correct-token")
		if recorder := setReviewStatus(t, "correct-token", 999999, "approved"); recorder.Code != http.StatusNotFound {
			t.Errorf("unknown review: status = %d, want 404", recorder.Code)
		}
		if recorder := setReviewStatus(t, "correct-token", 1, "pending"); recorder.Code != http.StatusBadRequest {
			t.Errorf("bad status: status = %d, want 400", recorder.Code)
		}
	})
}
