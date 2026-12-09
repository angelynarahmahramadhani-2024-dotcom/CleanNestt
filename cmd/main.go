package main

import (
	"fmt"
	"log"

	"cleannest/config"
	"cleannest/internal/app"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("   CLEANNEST - SISTEM MANAJEMEN LAUNDRY")
	fmt.Println("   Clean Architecture Backend (Golang)")
	fmt.Println("==================================================")

	cfg := config.LoadConfig()
	log.Printf("[CONFIG] Environment: %s | Port: %s | SQL DB: %v\n", cfg.AppEnv, cfg.AppPort, cfg.UseSQLDB)

	application := app.New(cfg)
	application.Run()
}
