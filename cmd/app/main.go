package main

import (
	"log"

	"nongma-connect.com/api_v2/internal/infrastructure/config"
)

func main() {
	// 1. โหลด Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Config Error:", err)
	}

	// 2. เรียกใช้ InitializeApp จาก Wire (ซึ่งจะไปสร้าง Server, Handler, Usecase ให้)
	server, err := InitializeApp(cfg)
	if err != nil {
		log.Fatal("DI Error:", err)
	}

	// 3. เริ่มรันแอป
	log.Printf("Server is starting on port %s", cfg.APP_PORT)
	if err := server.Start(); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
