package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Fungsi SeedContactData untuk isi data dummy
func SeedContactData() {
	contacts := []Contact{
		{
			Id:        uuid.New(),
			Name:      "Admin",
			Gender:    Male,
			Phone:     123456789,
			Email:     "admin@example.com",
			Created_at: time.Now(),
			Updated_at: time.Now(),
		},
		{
			Id:        uuid.New(),
			Name:      "Budi",
			Gender:    Male,
			Phone:     987654321,
			Email:     "budi@example.com",
			Created_at: time.Now(),
			Updated_at: time.Now(),
		},
		{
			Id:        uuid.New(),
			Name:      "Citra",
			Gender:    Female,
			Phone:     555123456,
			Email:     "citra@example.com",
			Created_at: time.Now(),
			Updated_at: time.Now(),
		},
	}

	// Masukkan ke DB
	for _, contact := range contacts {
		err := DB.Create(&contact).Error
		if err != nil {
			fmt.Println("Gagal insert:", contact.Name, err)
		}
	}
}
