package db

import (
	problem_model "github.com/Colossus345/algo-train-backend/internal/problem/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewConnection() (*gorm.DB, error) {
	dsn := "host=localhost user=test password=test dbname=test port=5432 sslmode=disable "
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	autoMigrate(db)
	return db, err
}

func autoMigrate(db *gorm.DB) {
	db.AutoMigrate(&problem_model.Problem{}, &problem_model.TestCase{})

}
