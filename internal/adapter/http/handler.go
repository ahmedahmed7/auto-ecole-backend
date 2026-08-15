// Package httphandler is the primary adapter.
// It translates HTTP requests into service calls and HTTP responses.
// Handlers depend only on port interfaces — never on concrete services or repos.
package httphandler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ahmedhachicha/workers/internal/port"
)

// ── helpers ───────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func pathID(r *http.Request, prefix string) string {
	id := strings.TrimPrefix(r.URL.Path, prefix)
	return strings.TrimPrefix(id, "/")
}

// ── Student ───────────────────────────────────────────────────────────────────

type StudentHandler struct{ Svc port.StudentService }

func (h *StudentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/students")
	switch {
	case r.Method == http.MethodPost && id == "":
		var body struct {
			Name     string `json:"name"`
			LastName string `json:"last_name"`
			Email    string `json:"email"`
			Phone    string `json:"phone"`
			Cin      int    `json:"cin"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		s, err := h.Svc.Create(body.Name, body.LastName, body.Email, body.Phone, body.Cin)
		if err != nil {
			status := http.StatusBadRequest
			msg := err.Error()
			if strings.Contains(msg, "existe déjà") {
				status = http.StatusConflict
			}
			writeError(w, status, msg)
			return
		}
		writeJSON(w, http.StatusCreated, s)

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List()
		writeJSON(w, http.StatusOK, list)

	case r.Method == http.MethodGet && id != "":
		s, err := h.Svc.Get(id)
		if err != nil {
			writeError(w, http.StatusNotFound, "student not found")
			return
		}
		writeJSON(w, http.StatusOK, s)

	case r.Method == http.MethodDelete && id != "":
		if err := h.Svc.Delete(id); err != nil {
			writeError(w, http.StatusNotFound, "student not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Instructor ────────────────────────────────────────────────────────────────

type InstructorHandler struct{ Svc port.InstructorService }

func (h *InstructorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/instructors")
	switch {
	case r.Method == http.MethodPost && id == "":
		var body struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Phone string `json:"phone"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		i, err := h.Svc.Create(body.Name, body.Email, body.Phone)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, i)

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List()
		writeJSON(w, http.StatusOK, list)

	case r.Method == http.MethodGet && id != "":
		i, err := h.Svc.Get(id)
		if err != nil {
			writeError(w, http.StatusNotFound, "instructor not found")
			return
		}
		writeJSON(w, http.StatusOK, i)

	case r.Method == http.MethodDelete && id != "":
		if err := h.Svc.Delete(id); err != nil {
			writeError(w, http.StatusNotFound, "instructor not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Lesson ────────────────────────────────────────────────────────────────────

type LessonHandler struct{ Svc port.LessonService }

func (h *LessonHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/lessons")
	switch {
	case r.Method == http.MethodPost && id == "":
		var body struct {
			StudentID    string    `json:"student_id"`
			InstructorID string    `json:"instructor_id"`
			ScheduledAt  time.Time `json:"scheduled_at"`
			DurationMins int       `json:"duration_mins"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		l, err := h.Svc.Schedule(body.StudentID, body.InstructorID, body.ScheduledAt, body.DurationMins)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, l)

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List()
		writeJSON(w, http.StatusOK, list)

	case r.Method == http.MethodDelete && id != "":
		if err := h.Svc.Cancel(id); err != nil {
			writeError(w, http.StatusNotFound, "lesson not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Exam ──────────────────────────────────────────────────────────────────────

type ExamHandler struct{ Svc port.ExamService }

func (h *ExamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			StudentID string `json:"student_id"`
			Type      string `json:"type"`
			Score     int    `json:"score"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		e, err := h.Svc.Record(body.StudentID, body.Type, body.Score)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, e)

	case http.MethodGet:
		list, _ := h.Svc.List(r.URL.Query().Get("student_id"))
		writeJSON(w, http.StatusOK, list)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Payment ───────────────────────────────────────────────────────────────────

type PaymentHandler struct{ Svc port.PaymentService }

func (h *PaymentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			StudentID   string `json:"student_id"`
			AmountCents int    `json:"amount_cents"`
			Description string `json:"description"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		p, err := h.Svc.Record(body.StudentID, body.AmountCents, body.Description)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, p)

	case http.MethodGet:
		list, _ := h.Svc.List(r.URL.Query().Get("student_id"))
		writeJSON(w, http.StatusOK, list)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Vehicule ──────────────────────────────────────────────────────────────────

type VehiculeHandler struct{ Svc port.VehiculeService }

func (h *VehiculeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/vehicules")
	switch {
	case r.Method == http.MethodPost && id == "":
		var body struct {
			CarNumber         string `json:"car_number"`
			Type              string `json:"type"`
			Model             string `json:"model"`
			Klm               int    `json:"klm"`
			InsuranceValidity string `json:"insurance_validity"`
			RoadPaper         string `json:"road_paper"`
			DateOfCirculation string `json:"date_of_circulation"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		parse := func(s string) (t time.Time) { t, _ = time.Parse(time.RFC3339, s); return }
		v, err := h.Svc.Add(body.CarNumber, body.Type, body.Model, body.Klm,
			parse(body.InsuranceValidity), parse(body.RoadPaper), parse(body.DateOfCirculation))
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, v)

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List()
		writeJSON(w, http.StatusOK, list)

	case r.Method == http.MethodDelete && id != "":
		if err := h.Svc.Delete(id); err != nil {
			writeError(w, http.StatusNotFound, "vehicule not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Auth ──────────────────────────────────────────────────────────────────────

type AuthHandler struct{ Svc port.AuthService }

func (h *AuthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	action := pathID(r, "/api/auth")
	fmt.Println(action)

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	switch action {
	case "signup":
		var body struct {
			Name     string `json:"name"`
			LastName string `json:"LastName"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "JSON invalide")
			return
		}
		user, token, err := h.Svc.Signup(body.Name, body.LastName, body.Email, body.Password)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"token": token,
			"user":  map[string]string{"id": user.ID, "name": user.Name, "email": user.Email},
		})

	case "login":
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "JSON invalide")
			return
		}
		user, token, err := h.Svc.Login(body.Email, body.Password)
		if err != nil {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"token": token,
			"user":  map[string]string{"id": user.ID, "name": user.Name, "email": user.Email},
		})

	default:
		writeError(w, http.StatusNotFound, "route introuvable")
	}
}

// ── JWT middleware ────────────────────────────────────────────────────────────

func JWTMiddleware(next http.Handler) http.Handler {
	secret := func() []byte {
		s := os.Getenv("JWT_SECRET")
		if s == "" {
			s = "change-me-in-production"
		}
		return []byte(s)
	}()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "token manquant")
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret, nil
		})
		if err != nil || !token.Valid {
			writeError(w, http.StatusUnauthorized, "token invalide")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ── CORS middleware ───────────────────────────────────────────────────────────

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
