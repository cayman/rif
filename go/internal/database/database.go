package database

import (
	"fmt"
	"log"
	"os"
	"rif/internal/consts/domains"
	"rif/internal/consts/env"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func New() (*gorm.DB, error) {
	dbUser := os.Getenv(env.EnvDBUser)
	dbPass := os.Getenv(env.EnvDBPassword)
	dbName := os.Getenv(env.EnvDBName)
	dbHost := os.Getenv(env.EnvDBHost)
	log.Printf("dbPass: %v", dbPass)
	if dbHost == "" {
		dbHost = domains.DefaultDBHost
	}

	dsn := fmt.Sprintf(domains.DSNFormat, dbUser, dbPass, dbHost, dbName)
	return gorm.Open(mysql.Open(dsn), &gorm.Config{})
}
