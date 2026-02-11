package config

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func DatabaseConnection() *gorm.DB {

	pass := "Kabilan1211@"

	dsn := "root:" + pass + "@tcp(127.0.0.1:3306)/crud"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("db not connected %v", err)
		return nil
	}

	return db

}
