package main

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
	"phonebook/configs/db"
	serverCfg "phonebook/configs/server"
	"phonebook/internal/app/server"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered from exception: ", r)
		}
	}()

	database, err := db.Postgres{}.Open(true)
	if err != nil {
		log.Println(err)
		return
	}

	config := serverCfg.LoadFromEnv()

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	server.NewController(database, e).InitRoutes()

	fmt.Printf("App Served on port %v \n\n", config.Port)
	e.Logger.Fatal(e.Start(":1323"))
}
