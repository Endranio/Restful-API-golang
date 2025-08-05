package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)
var DB *gorm.DB
type Contact struct {
	Id    			uuid.UUID 			`json:"id"`
	Name 			string				`json:"name" validate:"required,min=3,max=50"`
	Gender 			Gender				`json:"gender" validate:"required"`
	Phone 			int					`json:"phone" validate:"required"`
	Email 			string				`json:"email" validate:"required,email"  gorm:"unique"`
	Created_at 		time.Time			`json:"created_at"`
	Updated_at 		time.Time			`json:"updated_at"`
}

type Gender string

const (
    Male   Gender = "male"
    Female Gender = "female"
)
func (c *Contact) BeforeCreate(tx *gorm.DB) (err error) {
    
    if c.Id == uuid.Nil {
        c.Id = uuid.New()
    }

    
    now := time.Now()
    c.Created_at = now
    c.Updated_at = now
    return
}
