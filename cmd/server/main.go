package main


import (
	 "crm-learning-myself/internal/core/config"
	"log"
	"crm-learning-myself/platform/database"
	"net/http"
	"context"
	"time"
	"fmt"
	httpapi"crm-learning-myself/internal/http"

)



func main() {
	cfg, err := config.LoadConfig()

	

	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx,cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.Newpool(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close() //close the pool when main exits

	router := httpapi.NewRouter(func() error {
		pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer pingCancel()
		return pool.Ping(pingCtx)
	})

	// Initialize and start the server here, passing cfg and pool as needed.
	server := &http.Server{
	Addr: fmt.Sprintf(":%d", cfg.HTTPPort),
	Handler: router,
	}
	log.Printf("server running on :%d", cfg.HTTPPort)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}

	




}
