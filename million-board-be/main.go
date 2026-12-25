package main

import (
	"context"
	"log"
	"million_board/config"
	"million_board/game"
	"million_board/handlers"
	"million_board/middleware"
	"million_board/services"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func MUST_LOAD_ENV() {
	config.Load()
}

func MUST_CONNECT() {
	if err := services.ConnectMongo(config.MongoURI); err != nil {
		log.Panicf("couldn't connect to mongo db: %v", err)
	}
	log.Printf("connected to all 3rd party services")
}

func MUST_LOAD_STATE() {
	snapshot, err := services.Mongo.RetrieveLastSnapshot()
	if err != nil {
		log.Panicf("couldn't retrieve game state snapshot: %v", err)
	}
	if snapshot.Level_0_Packed_Zstd == nil {
		log.Printf("no snapshot found, starting from a fresh game state")
	} else {
		log.Printf("last game state found, restoring..")
		if err := game.DecodeSnapshot(snapshot); err != nil {
			log.Panicf("failed to decode snapshot: %v", err)
		}
		log.Printf("game state restored successfully!")
	}
}

func register_handlers() {
	// auth
	http.HandleFunc("/auth/register", handlers.HandleRegister)
	http.HandleFunc("/auth/login", handlers.HandleLogin)
	http.HandleFunc("/auth/verify", handlers.VerifyToken)

	// game
	http.HandleFunc("/game/playCell", handlers.HandlePlayCell)
	http.HandleFunc("/game/getUpdatedGrid", handlers.HandleGetUpdatedGrid)
	http.HandleFunc("/game/getGridSnapshot", handlers.HandleGetGridSnapshot)
	http.HandleFunc("/ping", handlers.HandlePing)
}

func main() {
	MUST_LOAD_ENV()
	MUST_CONNECT()
	MUST_LOAD_STATE()
	game.StartProcessing()
	register_handlers()
	log.Printf("server started!")

	// Start private metrics server (Port 2112) on localhost ONLY
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", services.PROM.GetMetricsHandler())
		log.Printf("Internal metrics server listening on 127.0.0.1:2112/metrics")
		if err := http.ListenAndServe("127.0.0.1:2112", mux); err != nil {
			log.Printf("Private metrics server failed: %v", err)
		}
	}()

	// Capture interrupt signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Apply Middleware (Prometheus, ActivePlayerTracking, LimitBody, CORS)
	handler_chain := services.PROM.Middleware(
		middleware.ActivePlayerTrackingMiddleware(
			middleware.LimitBodyMiddleware(
				middleware.CorsMiddleware(http.DefaultServeMux),
			),
		),
	)
	srv := &http.Server{
		Addr:    ":" + config.Port,
		Handler: handler_chain,
		// a slow client must not hold on to a connection forever
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	// Run server in a goroutine so that it doesn't block the signal listener
	go func() {
		log.Printf("Listening on :%s", config.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v\n", err)
		}
	}()

	// Block until a signal is received
	sig := <-stop
	log.Printf("Received signal: %v. Shutting down gracefully...", sig)

	// Create a context with timeout for formal shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server Shutdown Failed: %+v", err)
	}

	// --- CALLBACKS START ---
	game.StopProcessing()
	if err := game.PerformSnapshot(); err != nil {
		log.Printf("failed to perform snapshot: %v", err)
	}
	services.Mongo.Disconnect()
	// --- CALLBACKS END ---

	log.Println("Server exited properly.")
}
