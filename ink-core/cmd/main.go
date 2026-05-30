package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"ink-core/internal/database"
	"ink-core/internal/handler"
	"ink-core/internal/repository"
)

func main() {
	dbHost := flag.String("db-host", "localhost", "Database host")
	dbPort := flag.Int("db-port", 3306, "Database port")
	dbUser := flag.String("db-user", "root", "Database user")
	dbPass := flag.String("db-pass", "", "Database password")
	dbName := flag.String("db-name", "ink_monitor", "Database name")
	httpAddr := flag.String("addr", ":8080", "HTTP server address")
	flag.Parse()

	cfg := database.Config{
		Host:     *dbHost,
		Port:     *dbPort,
		User:     *dbUser,
		Password: *dbPass,
		DBName:   *dbName,
	}

	if err := database.Init(cfg); err != nil {
		log.Printf("Warning: Failed to connect to database: %v", err)
		log.Println("Running in mock mode without database")
	}
	defer database.Close()

	readingRepo := repository.NewReadingRepository(database.GetDB())
	teaSeedRepo := repository.NewTeaSeedRepository(database.GetDB())
	damperRepo := repository.NewDamperRepository(database.GetDB())
	h := handler.NewHandler(readingRepo, teaSeedRepo, damperRepo)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../ink-view/build/index.html")
	})

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("../ink-view/build/static"))))

	server := &http.Server{
	Addr: *httpAddr,
		Handler: corsMiddleware(mux),
	}

	go func() {
		log.Printf("=== 徽墨温度监控后端 (Ink-Core) 启动中...")
		log.Printf("HTTP server starting on %s", *httpAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
