package app

import (
	"fmt"
	"socio/internals/database"
	"socio/internals/server"
)

func Setup() {
	database.Config()
	server.Setup()
	app := server.New()

	if err := app.Listen(":3015"); err != nil {
		fmt.Println("Error Starting the server")
		panic(err)
	}

}
