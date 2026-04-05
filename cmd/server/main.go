package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"room-booking/internal/config"
	"room-booking/internal/handler"
	"room-booking/internal/repository"
	"room-booking/internal/service"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	// Connect to database
	db, err := repository.NewDB(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize services
	authSvc := service.NewAuthService(cfg.JWTSecret)
	roomSvc := service.NewRoomService(db)
	confSvc := service.NewConferenceService()
	scheduleSvc := service.NewScheduleService(db, cfg.SlotWindow)
	slotSvc := service.NewSlotService(db)
	bookingSvc := service.NewBookingService(db, confSvc)
	userSvc := service.NewUserService(db, cfg.JWTSecret)

	// Initialize handler
	h := handler.NewHandler(authSvc, roomSvc, scheduleSvc, slotSvc, bookingSvc, userSvc, cfg.JWTSecret)

	// Start background slot generation worker
	go slotWorker(ctx, scheduleSvc)

	// Start HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      h.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %d", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped")
}

func slotWorker(ctx context.Context, svc *service.ScheduleService) {
	if err := svc.GenerateSlotsForAllRooms(ctx); err != nil {
		log.Printf("Initial slot generation error: %v", err)
	}

	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := svc.GenerateSlotsForAllRooms(ctx); err != nil {
				log.Printf("Slot generation error: %v", err)
			}
		case <-ctx.Done():
			return
		}
	}
}
