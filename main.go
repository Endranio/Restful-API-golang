package main

import (
	"Contact/models"
	"Contact/routes"
	"net/http"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main(){

	db,err := gorm.Open(sqlite.Open("contact.db"),&gorm.Config{})
	if err != nil {
		panic("fail connetct to sqllite")
	}

	db.AutoMigrate(&models.Contact{})
	models.DB=db
	models.SeedContactData()
	router := routes.RegisterRoutes()

	http.ListenAndServe(":8080",router)
}