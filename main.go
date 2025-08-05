package main

import (
	"Contact/models"
	"Contact/routes"
	"net/http"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main(){

	db,err := gorm.Open(sqlite.Open("test.db"),&gorm.Config{})
	if err != nil {
		panic("fail connetct to sqllite")
	}

	db.AutoMigrate(&models.Contact{})
	models.DB=db
	router := routes.RegisterRoutes()

	http.ListenAndServe(":8080",router)
}