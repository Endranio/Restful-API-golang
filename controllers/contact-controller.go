package controllers

import (
	"Contact/models"
	"Contact/validators"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)


func GetContact(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	gender := r.URL.Query().Get("gender")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := models.DB.Model(&models.Contact{})

	if gender != "" {
		query = query.Where("gender = ?", strings.ToLower(gender))
	}

	var total int64
	query.Count(&total)

	var contacts []models.Contact
	if err := query.Offset(offset).Limit(limit).Find(&contacts).Error; err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":    contacts,
		"page":    page,
		"limit":   limit,
		"total":   total,
		"filters": map[string]string{
			"gender": gender,
		},
	})
}

func CreateContact(w http.ResponseWriter, r *http.Request) {
	 w.Header().Set("Content-Type", "application/json")

    var contact models.Contact
    json.NewDecoder(r.Body).Decode(&contact)
    
    errors := validators.ValidateContact(contact)
    if errors != nil {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]interface{}{"errors": errors})
        return
    }

    
    if err := models.DB.Create(&contact).Error; err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]interface{}{
    "message": "Contact created",
    "data": contact,
})
}

func GetContactByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	idParam := params["id"]

	id, err := uuid.Parse(idParam)
	if err != nil || id == uuid.Nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Id wrong"})
		return
	}

	var contact models.Contact
	if err := models.DB.First(&contact, "id = ?", id).Error; err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Contact not found"})
		return
	}

	json.NewEncoder(w).Encode(contact)
}

func UpdateContact(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	idParam := params["id"]

	
	id, err := uuid.Parse(idParam)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Id wrong"})
		return
	}

	
	var contact models.Contact
	if err := models.DB.First(&contact, "id = ?", id).Error; err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Contact not found"})
		return
	}

	
	var updatedData models.Contact
	json.NewDecoder(r.Body).Decode(&updatedData)

	
	updatedData.Id = contact.Id 
	updatedData.Created_at = contact.Created_at 

	errors := validators.ValidateContact(updatedData)
	if errors != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"errors": errors})
		return
	}

	
	updatedData.Updated_at = time.Now()

	
	if err := models.DB.Save(&updatedData).Error; err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
    "message": "Contact updated",
    "data": updatedData,
})
}

func DeleteContact(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	idParam := params["id"]

	id, err := uuid.Parse(idParam)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Id wrong"})
		return
	}

	var contact models.Contact
	if err := models.DB.First(&contact, "id = ?", id).Error; err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Contact not found"})
		return
	}

	if err := models.DB.Delete(&contact).Error; err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Contact Deleted"})
}