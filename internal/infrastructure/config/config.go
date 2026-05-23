package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	APP_PORT string `mapstructure:"APP_PORT"`

	DB_HOST     string `mapstructure:"DB_HOST"`
	DB_PORT     string `mapstructure:"DB_PORT"`
	DB_USER     string `mapstructure:"DB_USER"`
	DB_PASSWORD string `mapstructure:"DB_PASSWORD"`
	DB_NAME     string `mapstructure:"DB_NAME"`

	REDIS_URL      string `mapstructure:"REDIS_URL"`
	REDIS_PASSWORD string `mapstructure:"REDIS_PASSWORD"`
	REDIS_DB       int    `mapstructure:"REDIS_DB"`

	JWTSecret string `mapstructure:"JWT_SECRET"`

	GOOGLE_CLIENT_ID     string `mapstructure:"GOOGLE_CLIENT_ID"`
	GOOGLE_CLIENT_SECRET string `mapstructure:"GOOGLE_CLIENT_SECRET"`
}

func LoadConfig() (*Config, error) {
	v := viper.New()

	// 1. บอกให้ Viper มองหาค่าจาก Environment Variables ของ OS ก่อนเสมอ
	v.AutomaticEnv()

	// 2. บอกให้ Viper ลองมองหาไฟล์ .env ตาม Environment
	for _, env := range []string{"dev", "staging", "test"} {
		if strings.ContainsAny(os.Getenv("APP_ENV"), env) {
			v.SetConfigFile(fmt.Sprintf(".env.%s", env))
			v.SetConfigType("env")
			break
		}
	}

	// 3. สั่งอ่านไฟล์ (ถ้าหาไฟล์ไม่เจอ ให้ข้ามไป ไม่ต้อง Panic)
	if err := v.ReadInConfig(); err != nil {
		// ถ้าไม่เจอไฟล์ .env บน Server ก็ไม่เป็นไร เพราะ Viper จะไปเอาค่าจาก OS/PM2 มาให้เอง
		log.Println("Config file .env not found, using Environment Variables")
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
