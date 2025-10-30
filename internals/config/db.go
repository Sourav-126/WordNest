package config

import (
	"socio/internals/database"
	"socio/models/friendship"
	"socio/models/posts"
	"socio/models/users"
)

func AutoMigration() {
	database.Client().AutoMigrate(&users.Users{}, &friendship.Friendship{}, &posts.Posts{})

}
