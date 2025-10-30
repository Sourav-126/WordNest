package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Client() *gorm.DB {
	return DB
}

func Config() {
	dsn := "user=neondb_owner password=npg_UmK6Zg2xiDAG host=ep-long-meadow-aegu93bt-pooler.c-2.us-east-2.aws.neon.tech dbname=neondb port=5432 sslmode=require channel_binding=require"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to Connect to the database %v", err)
		panic(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get underlying database object: %v", err)
		panic(err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
		panic(err)
	}
	DB = db
	log.Println("Database connection established")

}
