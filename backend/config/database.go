package config

import (
	"fmt"
	"technical-test/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		Env("DB_USER"), Env("DB_PASS"), Env("DB_HOST"), Env("DB_PORT"), Env("DB_NAME"))
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	DB = db
	DB.AutoMigrate(&models.User{}, &models.Supplier{}, &models.Item{}, &models.Purchasing{}, &models.PurchasingDetail{})

	RunSeeder()
}
