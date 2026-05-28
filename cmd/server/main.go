package main

import (
	"crypto/tls"
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"

	"github.com/MatveySotnikov/go-https/internal/config"
	"github.com/MatveySotnikov/go-https/internal/httpapi"
	"github.com/MatveySotnikov/go-https/internal/student"
)

func main() {
	cfg := config.New()

	db, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	repo := student.NewRepo(db)

	stmt, err := repo.PrepareGetByID()
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	handler := httpapi.NewHandler(repo, stmt)

	// HTTP-сервер для редиректа
	go func() {
		redirectMux := http.NewServeMux()
		redirectMux.HandleFunc("/", handler.RedirectHandler)
		log.Println("HTTP redirect server started on http://localhost:8080")
		if err := http.ListenAndServe(":8080", redirectMux); err != nil {
			log.Fatal(err)
		}
	}()

	// Основной HTTPS-сервер
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/students", handler.GetStudentByID)
	mux.HandleFunc("/students/unsafe", handler.UnsafeGetStudentByID)
	mux.HandleFunc("/students/by-email", handler.GetStudentByEmail)

	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		log.Fatal(err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}

	server := &http.Server{
		Addr:      cfg.Addr, // :8443
		Handler:   mux,
		TLSConfig: tlsConfig,
	}

	log.Println("HTTPS server started on https://localhost:8443")
	err = server.ListenAndServeTLS("", "")
	if err != nil {
		log.Fatal(err)
	}
}
