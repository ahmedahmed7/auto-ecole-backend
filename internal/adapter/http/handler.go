// Package httphandler is the primary adapter.
// It translates HTTP requests into service calls and HTTP responses.
// Handlers depend only on port interfaces — never on concrete services or repos.
package httphandler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ahmedhachicha/workers/internal/domain"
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

func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", s)
}

func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func formatDateTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func readStringField(raw map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		if v, ok := raw[key]; ok {
			var s string
			if err := json.Unmarshal(v, &s); err == nil {
				return s
			}
		}
	}
	return ""
}

type ctxKey string

const userIDContextKey ctxKey = "user_id"

func currentUserID(r *http.Request) string {
	id, _ := r.Context().Value(userIDContextKey).(string)
	return id
}

type userResponse struct {
	ID            string   `json:"id"`
	RoleType      string   `json:"role_type"`
	Nom           string   `json:"nom"`
	Prenom        string   `json:"prenom"`
	DateNaissance string   `json:"date_de_naissance"`
	Cin           string   `json:"cin"`
	Email         *string  `json:"email,omitempty"`
	NumTelephone  string   `json:"num_telephone"`
	Roles         []string `json:"roles,omitempty"`
}

type studentResponse struct {
	userResponse
	MoniteurID  string `json:"moniteur_id"`
	Lunette     bool   `json:"lunette"`
	Observation string `json:"observation"`
}

type instructorResponse struct {
	userResponse
	DateValiditePermis   string `json:"date_validite_permis"`
	DateValiditeLiscence string `json:"date_validite_liscence"`
	Specialite           string `json:"specialite"`
	Status               string `json:"status"`
}

type lessonResponse struct {
	ID            string `json:"id"`
	MoniteurID    string `json:"moniteur_id"`
	CandidatID    string `json:"candidat_id"`
	DateHDebut    string `json:"date_h_debut"`
	DateHFin      string `json:"date_h_fin"`
	LieuRencontre string `json:"lieu_rencontre"`
}

type examResponse struct {
	ID          string  `json:"id"`
	CandidatID  string  `json:"candidat_id"`
	Nature      string  `json:"nature"`
	Categorie   string  `json:"categorie"`
	DateExamen  string  `json:"date_examen"`
	Centre      string  `json:"centre"`
	Convocation string  `json:"convocation"`
	NumeroListe string  `json:"numero_liste"`
	Etat        string  `json:"etat"`
	VehiculeID  *string `json:"vehicule_id,omitempty"`
}

type paymentResponse struct {
	ID           string  `json:"id"`
	CandidatID   string  `json:"candidat_id"`
	MoniteurID   string  `json:"moniteur_id"`
	DatePaiement string  `json:"date_paiement"`
	Montant      float64 `json:"montant"`
}

type vehiculeResponse struct {
	ID                    string `json:"id"`
	MoniteurID            string `json:"moniteur_id"`
	Immatriculation       string `json:"immatriculation"`
	Type                  string `json:"type"`
	Categorie             string `json:"categorie"`
	FeuilleDeRoute        string `json:"feuille_de_route"`
	DateVisiteTechnique   string `json:"date_visite_technique"`
	DateAssurance         string `json:"date_assurance"`
	DateMiseEnCirculation string `json:"date_mise_en_circulation"`
	NbKlm                 int    `json:"nb_klm"`
}

func toUserResponse(u domain.Utilisateur) userResponse {
	return userResponse{
		ID:            u.ID,
		RoleType:      u.RoleType,
		Nom:           u.Nom,
		Prenom:        u.Prenom,
		DateNaissance: formatDate(u.DateNaissance),
		Cin:           u.Cin,
		Email:         u.Email,
		NumTelephone:  u.NumTelephone,
		Roles:         u.Roles,
	}
}

func toStudentResponse(c domain.Candidat) studentResponse {
	return studentResponse{
		userResponse: toUserResponse(c.Utilisateur),
		MoniteurID:   c.MoniteurID,
		Lunette:      c.Lunette,
		Observation:  c.Observation,
	}
}

func toInstructorResponse(m domain.Moniteur) instructorResponse {
	return instructorResponse{
		userResponse:         toUserResponse(m.Utilisateur),
		DateValiditePermis:   formatDate(m.DateValiditePermis),
		DateValiditeLiscence: formatDate(m.DateValiditeLiscence),
		Specialite:           m.Specialite,
		Status:               m.Status,
	}
}

func toLessonResponse(c domain.Crenau) lessonResponse {
	return lessonResponse{
		ID:            c.ID,
		MoniteurID:    c.MoniteurID,
		CandidatID:    c.CandidatID,
		DateHDebut:    formatDateTime(c.DateHDebut),
		DateHFin:      formatDateTime(c.DateHFin),
		LieuRencontre: c.LieuRencontre,
	}
}

func toExamResponse(e domain.Examen) examResponse {
	resp := examResponse{
		ID:          e.ID,
		CandidatID:  e.CandidatID,
		Nature:      e.Nature,
		Categorie:   e.Categorie,
		DateExamen:  formatDate(e.DateExamen),
		Centre:      e.Centre,
		Convocation: e.Convocation,
		NumeroListe: e.NumeroListe,
		Etat:        e.Etat,
	}
	if e.VehiculeID != nil {
		resp.VehiculeID = e.VehiculeID
	}
	return resp
}

func toPaymentResponse(p domain.Paiement) paymentResponse {
	return paymentResponse{
		ID:           p.ID,
		CandidatID:   p.CandidatID,
		MoniteurID:   p.MoniteurID,
		DatePaiement: formatDate(p.DatePaiement),
		Montant:      p.Montant,
	}
}

func toVehiculeResponse(v domain.Vehicule) vehiculeResponse {
	return vehiculeResponse{
		ID:                    v.ID,
		MoniteurID:            v.MoniteurID,
		Immatriculation:       v.Immatriculation,
		Type:                  v.Type,
		Categorie:             v.Categorie,
		FeuilleDeRoute:        formatDate(v.FeuilleDeRoute),
		DateVisiteTechnique:   formatDate(v.DateVisiteTechnique),
		DateAssurance:         formatDate(v.DateAssurance),
		DateMiseEnCirculation: formatDate(v.DateMiseEnCirculation),
		NbKlm:                 v.NbKlm,
	}
}

// ── Student (Candidat) ────────────────────────────────────────────────────────

type StudentHandler struct{ Svc port.StudentService }

func (h *StudentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/students")
	moniteurID := currentUserID(r)
	if moniteurID == "" {
		writeError(w, http.StatusUnauthorized, "token invalide")
		return
	}
	switch {
	case r.Method == http.MethodPost && id == "":
		var raw map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		lunette := false
		if v, ok := raw["lunette"]; ok {
			_ = json.Unmarshal(v, &lunette)
		}
		dateNaissance, err := parseTime(readStringField(raw, "date_de_naissance", "date_naissance", "dateNaissance"))
		if err != nil || dateNaissance.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_naissance")
			return
		}
		s, err := h.Svc.Create(
			moniteurID,
			readStringField(raw, "nom"),
			readStringField(raw, "prenom"),
			readStringField(raw, "cin"),
			readStringField(raw, "email"),
			readStringField(raw, "num_telephone"),
			dateNaissance,
			lunette,
			readStringField(raw, "observation"),
		)
		if err != nil {
			status := http.StatusBadRequest
			msg := err.Error()
			if strings.Contains(msg, "existe déjà") {
				status = http.StatusConflict
			}
			writeError(w, status, msg)
			return
		}
		writeJSON(w, http.StatusCreated, toStudentResponse(s))

	case r.Method == http.MethodPut && id != "":
		var raw map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		lunette := false
		if v, ok := raw["lunette"]; ok {
			_ = json.Unmarshal(v, &lunette)
		}
		dateNaissance, err := parseTime(readStringField(raw, "date_de_naissance", "date_naissance", "dateNaissance"))
		if err != nil || dateNaissance.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_naissance")
			return
		}
		updated, err := h.Svc.Update(
			moniteurID,
			id,
			readStringField(raw, "nom"),
			readStringField(raw, "prenom"),
			readStringField(raw, "cin"),
			readStringField(raw, "email"),
			readStringField(raw, "num_telephone"),
			dateNaissance,
			lunette,
			readStringField(raw, "observation"),
		)
		if err != nil {
			status := http.StatusBadRequest
			msg := err.Error()
			if strings.Contains(msg, "not found") {
				status = http.StatusNotFound
			}
			if strings.Contains(msg, "existe déjà") {
				status = http.StatusConflict
			}
			writeError(w, status, msg)
			return
		}
		writeJSON(w, http.StatusOK, toStudentResponse(updated))

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List(moniteurID)
		resp := make([]studentResponse, 0, len(list))
		for _, item := range list {
			resp = append(resp, toStudentResponse(item))
		}
		writeJSON(w, http.StatusOK, resp)

	case r.Method == http.MethodGet && id != "":
		s, err := h.Svc.Get(moniteurID, id)
		if err != nil {
			writeError(w, http.StatusNotFound, "student not found")
			return
		}
		writeJSON(w, http.StatusOK, toStudentResponse(s))

	case r.Method == http.MethodDelete && id != "":
		if err := h.Svc.Delete(moniteurID, id); err != nil {
			writeError(w, http.StatusNotFound, "student not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Instructor (Moniteur) ─────────────────────────────────────────────────────

type InstructorHandler struct{ Svc port.InstructorService }

func (h *InstructorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/instructors")
	switch {
	case r.Method == http.MethodPost && id == "me/promote":
		userID := currentUserID(r)
		if userID == "" {
			writeError(w, http.StatusUnauthorized, "token invalide")
			return
		}
		var raw map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		dateValiditePermis, err := parseTime(readStringField(raw, "date_validite_permis"))
		if err != nil || dateValiditePermis.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_validite_permis")
			return
		}
		dateValiditeLiscence, err := parseTime(readStringField(raw, "date_validite_liscence"))
		if err != nil || dateValiditeLiscence.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_validite_liscence")
			return
		}
		i, err := h.Svc.PromoteFromUser(
			userID,
			readStringField(raw, "specialite"),
			dateValiditePermis,
			dateValiditeLiscence,
		)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, toInstructorResponse(i))

	case r.Method == http.MethodPost && id == "":
		var raw map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		dateNaissance, err := parseTime(readStringField(raw, "date_de_naissance", "date_naissance", "dateNaissance"))
		if err != nil || dateNaissance.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_naissance")
			return
		}
		dateValiditePermis, err := parseTime(readStringField(raw, "date_validite_permis"))
		if err != nil || dateValiditePermis.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_validite_permis")
			return
		}
		dateValiditeLiscence, err := parseTime(readStringField(raw, "date_validite_liscence"))
		if err != nil || dateValiditeLiscence.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_validite_liscence")
			return
		}
		i, err := h.Svc.Create(
			readStringField(raw, "nom"),
			readStringField(raw, "prenom"),
			readStringField(raw, "cin"),
			readStringField(raw, "email"),
			readStringField(raw, "num_telephone"),
			readStringField(raw, "specialite"),
			dateNaissance,
			dateValiditePermis,
			dateValiditeLiscence,
		)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, toInstructorResponse(i))

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List()
		resp := make([]instructorResponse, 0, len(list))
		for _, item := range list {
			resp = append(resp, toInstructorResponse(item))
		}
		writeJSON(w, http.StatusOK, resp)

	case r.Method == http.MethodGet && id != "":
		i, err := h.Svc.Get(id)
		if err != nil {
			writeError(w, http.StatusNotFound, "instructor not found")
			return
		}
		writeJSON(w, http.StatusOK, toInstructorResponse(i))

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

// ── Lesson (Crenau) ───────────────────────────────────────────────────────────

type LessonHandler struct{ Svc port.LessonService }

func (h *LessonHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/lessons")
	moniteurID := currentUserID(r)
	if moniteurID == "" {
		writeError(w, http.StatusUnauthorized, "token invalide")
		return
	}
	switch {
	case r.Method == http.MethodPost && id == "":
		var body struct {
			CandidatID    string `json:"candidat_id"`
			DateHDebut    string `json:"date_h_debut"`
			DateHFin      string `json:"date_h_fin"`
			LieuRencontre string `json:"lieu_rencontre"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		dateHDebut, err := parseTime(body.DateHDebut)
		if err != nil || dateHDebut.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_h_debut")
			return
		}
		dateHFin, err := parseTime(body.DateHFin)
		if err != nil || dateHFin.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_h_fin")
			return
		}
		l, err := h.Svc.Schedule(moniteurID, body.CandidatID, dateHDebut, dateHFin, body.LieuRencontre)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, toLessonResponse(l))

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List(moniteurID)
		resp := make([]lessonResponse, 0, len(list))
		for _, item := range list {
			resp = append(resp, toLessonResponse(item))
		}
		writeJSON(w, http.StatusOK, resp)

	case r.Method == http.MethodDelete && id != "":
		if err := h.Svc.Cancel(moniteurID, id); err != nil {
			writeError(w, http.StatusNotFound, "lesson not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Exam (Examen) ─────────────────────────────────────────────────────────────

type ExamHandler struct{ Svc port.ExamService }

func (h *ExamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			CandidatID  string `json:"candidat_id"`
			Nature      string `json:"nature"`
			Categorie   string `json:"categorie"`
			DateExamen  string `json:"date_examen"`
			Centre      string `json:"centre"`
			Convocation string `json:"convocation"`
			NumeroListe string `json:"numero_liste"`
			Etat        string `json:"etat"`
			VehiculeID  string `json:"vehicule_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		dateExamen, err := parseTime(body.DateExamen)
		if err != nil || dateExamen.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_examen")
			return
		}
		e, err := h.Svc.Record(body.CandidatID, body.Nature, body.Categorie, body.Centre, body.Convocation, body.NumeroListe, body.Etat, dateExamen, body.VehiculeID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, toExamResponse(e))

	case http.MethodGet:
		candidatID := r.URL.Query().Get("candidat_id")
		if candidatID == "" {
			candidatID = r.URL.Query().Get("student_id")
		}
		list, _ := h.Svc.List(candidatID)
		resp := make([]examResponse, 0, len(list))
		for _, item := range list {
			resp = append(resp, toExamResponse(item))
		}
		writeJSON(w, http.StatusOK, resp)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Payment (Paiement) ────────────────────────────────────────────────────────

type PaymentHandler struct{ Svc port.PaymentService }

func (h *PaymentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	moniteurID := currentUserID(r)
	if moniteurID == "" {
		writeError(w, http.StatusUnauthorized, "token invalide")
		return
	}
	switch r.Method {
	case http.MethodPost:
		var body struct {
			CandidatID   string  `json:"candidat_id"`
			Montant      float64 `json:"montant"`
			DatePaiement string  `json:"date_paiement"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		datePaiement, err := parseTime(body.DatePaiement)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid date_paiement")
			return
		}
		p, err := h.Svc.Record(moniteurID, body.CandidatID, body.Montant, datePaiement)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, toPaymentResponse(p))

	case http.MethodGet:
		list, _ := h.Svc.List(moniteurID)
		resp := make([]paymentResponse, 0, len(list))
		for _, item := range list {
			resp = append(resp, toPaymentResponse(item))
		}
		writeJSON(w, http.StatusOK, resp)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ── Vehicule ──────────────────────────────────────────────────────────────────

type VehiculeHandler struct{ Svc port.VehiculeService }

func (h *VehiculeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := pathID(r, "/vehicules")
	moniteurID := currentUserID(r)
	if moniteurID == "" {
		writeError(w, http.StatusUnauthorized, "token invalide")
		return
	}
	switch {
	case r.Method == http.MethodPost && id == "":
		var body struct {
			Immatriculation       string `json:"immatriculation"`
			Type                  string `json:"type"`
			Categorie             string `json:"categorie"`
			NbKlm                 int    `json:"nb_klm"`
			FeuilleDeRoute        string `json:"feuille_de_route"`
			DateVisiteTechnique   string `json:"date_visite_technique"`
			DateAssurance         string `json:"date_assurance"`
			DateMiseEnCirculation string `json:"date_mise_en_circulation"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		feuilleDeRoute, err := parseTime(body.FeuilleDeRoute)
		if err != nil || feuilleDeRoute.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid feuille_de_route")
			return
		}
		dateVisiteTechnique, err := parseTime(body.DateVisiteTechnique)
		if err != nil || dateVisiteTechnique.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_visite_technique")
			return
		}
		dateAssurance, err := parseTime(body.DateAssurance)
		if err != nil || dateAssurance.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_assurance")
			return
		}
		dateMiseEnCirculation, err := parseTime(body.DateMiseEnCirculation)
		if err != nil || dateMiseEnCirculation.IsZero() {
			writeError(w, http.StatusBadRequest, "invalid date_mise_en_circulation")
			return
		}
		v, err := h.Svc.Add(moniteurID, body.Immatriculation, body.Type, body.Categorie, body.NbKlm,
			feuilleDeRoute, dateVisiteTechnique, dateAssurance, dateMiseEnCirculation)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, toVehiculeResponse(v))

	case r.Method == http.MethodGet && id == "":
		list, _ := h.Svc.List(moniteurID)
		resp := make([]vehiculeResponse, 0, len(list))
		for _, item := range list {
			resp = append(resp, toVehiculeResponse(item))
		}
		writeJSON(w, http.StatusOK, resp)

	case r.Method == http.MethodDelete && id != "":
		if err := h.Svc.Delete(moniteurID, id); err != nil {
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
	action := pathID(r, "/auth")
	fmt.Println(action)

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	switch action {
	case "signup":
		var raw map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeError(w, http.StatusBadRequest, "JSON invalide")
			return
		}
		getString := func(keys ...string) string {
			for _, key := range keys {
				if v, ok := raw[key]; ok {
					var s string
					if err := json.Unmarshal(v, &s); err == nil {
						return s
					}
				}
			}
			return ""
		}
		body := struct {
			Nom          string
			Prenom       string
			Cin          string
			Email        string
			NumTelephone string
			Password     string
		}{
			Nom:          getString("nom"),
			Prenom:       getString("prenom"),
			Cin:          getString("cin"),
			Email:        getString("email"),
			NumTelephone: getString("num_telephone"),
			Password:     getString("password"),
		}
		dateNaissance := getString("date_de_naissance", "date_naissance", "dateNaissance", "date_de_naissance")
		parsedDate, err := parseTime(dateNaissance)
		if err != nil || parsedDate.IsZero() {
			writeError(w, http.StatusBadRequest, "date_naissance invalide")
			return
		}
		user, token, err := h.Svc.Signup(body.Nom, body.Prenom, body.Cin, body.Email, body.NumTelephone, parsedDate, body.Password)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"token": token,
			"user":  toUserResponse(user),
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
			"user":  toUserResponse(user),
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
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			writeError(w, http.StatusUnauthorized, "token invalide")
			return
		}
		sub, _ := claims["sub"].(string)
		if sub == "" {
			writeError(w, http.StatusUnauthorized, "token invalide")
			return
		}
		ctx := context.WithValue(r.Context(), userIDContextKey, sub)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ── CORS middleware ───────────────────────────────────────────────────────────

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
