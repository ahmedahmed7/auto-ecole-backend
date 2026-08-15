package main

import (
	"log"
	"net/http"

	httphandler "github.com/ahmedhachicha/workers/internal/adapter/http"
	"github.com/ahmedhachicha/workers/internal/adapter/postgres"
	"github.com/ahmedhachicha/workers/internal/service"
)

func main() {
	// ── Database connection + AutoMigrate ─────────────────────────────
	db, err := postgres.Connect()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	log.Println("Connected to PostgreSQL — migrations applied")

	// ── Secondary adapters (PostgreSQL repositories) ──────────────────
	studentRepo := postgres.NewStudentRepository(db)
	instructorRepo := postgres.NewInstructorRepository(db)
	lessonRepo := postgres.NewLessonRepository(db)
	examRepo := postgres.NewExamRepository(db)
	paymentRepo := postgres.NewPaymentRepository(db)
	userRepo := postgres.NewUserRepository(db)
	vehiculeRepo := postgres.NewVehiculeRepository(db)

	// ── Services (business logic) ─────────────────────────────────────
	studentSvc := service.NewStudentService(studentRepo)
	instructorSvc := service.NewInstructorService(instructorRepo)
	lessonSvc := service.NewLessonService(lessonRepo, studentRepo, instructorRepo)
	examSvc := service.NewExamService(examRepo, studentRepo)
	paymentSvc := service.NewPaymentService(paymentRepo, studentRepo)
	authSvc := service.NewAuthService(userRepo)
	vehiculeSvc := service.NewVehiculeService(vehiculeRepo)

	// ── Primary adapter (HTTP) ────────────────────────────────────────
	mux := http.NewServeMux()

	api := http.NewServeMux()

	// Public auth routes
	api.Handle("/auth/signup", &httphandler.AuthHandler{Svc: authSvc})
	api.Handle("/auth/login", &httphandler.AuthHandler{Svc: authSvc})

	// Protected routes
	protected := http.NewServeMux()

	protected.Handle("/students/", &httphandler.StudentHandler{Svc: studentSvc})
	protected.Handle("/students", &httphandler.StudentHandler{Svc: studentSvc})

	protected.Handle("/instructors/", &httphandler.InstructorHandler{Svc: instructorSvc})
	protected.Handle("/instructors", &httphandler.InstructorHandler{Svc: instructorSvc})

	protected.Handle("/lessons/", &httphandler.LessonHandler{Svc: lessonSvc})
	protected.Handle("/lessons", &httphandler.LessonHandler{Svc: lessonSvc})

	protected.Handle("/exams", &httphandler.ExamHandler{Svc: examSvc})
	protected.Handle("/payments", &httphandler.PaymentHandler{Svc: paymentSvc})

	protected.Handle("/vehicules/", &httphandler.VehiculeHandler{Svc: vehiculeSvc})
	protected.Handle("/vehicules", &httphandler.VehiculeHandler{Svc: vehiculeSvc})

	// Toutes les routes protégées
	api.Handle(
		"/",
		httphandler.JWTMiddleware(protected),
	)

	// /api est écrit UNE SEULE FOIS
	mux.Handle(
		"/api/",
		http.StripPrefix("/api", api),
	)
	addr := ":8080"
	log.Printf("Auto École API listening on %s", addr)
	if err := http.ListenAndServe(addr, httphandler.CORSMiddleware(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
