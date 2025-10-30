package friendship

import (
	"socio/models/users"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Friendship struct {
	gorm.Model
	User_ID   uuid.UUID `gorm:"uniqueIndex:idx_user_frnd" json:"user_id"`
	Friend_ID uuid.UUID `gorm:"uniqueIndex:idx_user_frnd" json:"frnd_id"`

	User   users.Users `gorm:"foreignKey:User_ID;references:ID"   json:"-"`
	Friend users.Users `gorm:"foreignKey:Friend_ID;references:ID"   json:"-"`
}
