package posts

import (
	"socio/models/users"
	"time"

	"github.com/google/uuid"
)

type Posts struct {
	ID        uuid.UUID `gorm:"type:uuid; default:uuid_generate_v4()" json:"id"`
	Content   string    `json:"content"`
	User_ID   uuid.UUID `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_id"`

	User users.Users `gorm:"foreignKey:User_ID;references:ID"   json:"-"`
}
