package database

import (
	"fmt"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func New() (*gorm.DB, error) {
	dbUser := os.Getenv(EnvDBUser)
	dbPass := os.Getenv(EnvDBPass)
	dbName := os.Getenv(EnvDBName)
	dbHost := os.Getenv(EnvDBHost)
	if dbHost == "" {
		dbHost = DefaultDBHost
	}

	dsn := fmt.Sprintf(DSNFormat, dbUser, dbPass, dbHost, dbName)
	return gorm.Open(mysql.Open(dsn), &gorm.Config{})
}
