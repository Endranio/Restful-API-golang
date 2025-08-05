package routes

import (
	"Contact/controllers"
	"github.com/gorilla/mux"
	
)

func RegisterRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/contact", controllers.CreateContact).Methods("POST")
	r.HandleFunc("/contact", controllers.GetContact).Methods("GET")
	r.HandleFunc("/contact/{id}", controllers.GetContactByID).Methods("GET")
	r.HandleFunc("/contact/{id}", controllers.UpdateContact).Methods("PUT")
	r.HandleFunc("/contact/{id}", controllers.DeleteContact).Methods("DELETE")

	return r
}
