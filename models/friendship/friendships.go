package friendship

import (
	"context"
	"fmt"
	"socio/internals/database"
	"socio/internals/dto"
	"socio/models/users"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Friendship struct {
	gorm.Model
	User_ID   uuid.UUID `gorm:"uniqueIndex:idx_user_frnd" json:"user_id"`
	Friend_ID uuid.UUID `gorm:"uniqueIndex:idx_user_frnd" json:"frnd_id"`

	User       users.Users      `gorm:"foreignKey:User_ID;references:ID"   json:"-"`
	Friend     users.Users      `gorm:"foreignKey:Friend_ID;references:ID"   json:"-"`
	Friends    *dto.Friends     `gorm:"-"`
	AllFriends []dto.AllFriends `gorm:"-"`
}

func New() *Friendship {
	return &Friendship{}
}

func (f *Friendship) Create(ctx context.Context) error {
	if err := database.Client().Table("friendships").Create(&f.Friends).Error; err != nil {
		fmt.Printf("Unable to create user: %v", err)
		return err
	}

	return nil
}

func (f *Friendship) Get(ctx context.Context) error {
	if err := database.Client().Table("friendships").Where("user_id=?", f.User_ID).Find(&f.AllFriends).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			fmt.Printf("Error getting user: %v\n", err)
			return err
		}
	}
	return nil
}

func (f *Friendship) Delete(ctx context.Context) error {
	if err := database.Client().Where("user_id=?", f.User_ID).Where("friend_id=?", f.Friend_ID).Unscoped().Delete(f).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			fmt.Printf("Error Getting User :%v\n", err)
			return err

		}
	}
	return nil
}
