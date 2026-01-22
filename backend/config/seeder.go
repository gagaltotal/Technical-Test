package config

import (
	"technical-test/models"
	"technical-test/utils"
)

func RunSeeder() {
	seedUser()
	seedItems()
	seedSuppliers()
}

func seedUser() {
	var count int64
	DB.Model(&models.User{}).Where("username = ?", "admin").Count(&count)
	if count == 0 {
		DB.Create(&models.User{
			Username: "admin",
			Password: utils.HashPassword("admin123"),
			Role:     "admin",
		})
	}
}

func seedItems() {
	var count int64
	DB.Model(&models.Item{}).Count(&count)
	if count == 0 {
		items := []models.Item{
			{Name: "Keyboard", Stock: 50, Price: 150000},
			{Name: "Mouse", Stock: 100, Price: 80000},
			{Name: "Monitor", Stock: 30, Price: 1200000},
		}
		DB.Create(&items)
	}
}

func seedSuppliers() {
	var count int64
	DB.Model(&models.Supplier{}).Count(&count)
	if count == 0 {
		suppliers := []models.Supplier{
			{Name: "PT Sumber Jaya", Email: "sj@mail.com", Address: "Banten"},
			{Name: "PT Makmur Abadi", Email: "ma@mail.com", Address: "Tangerang"},
		}
		DB.Create(&suppliers)
	}
}
