package app

import (
	"ctfOffShore/config"
	"ctfOffShore/database"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func SetupAndRunApp() error {
	err := config.LoadENV()
	if err != nil {
		return err
	}

	err = database.SetupAWSClient()
	if err != nil {
		return err
	}

	app := fiber.New(fiber.Config{
		BodyLimit: 16 * 1024 * 1024,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
	}))

	// app := fiber.New(fiber.Config{
	// 	BodyLimit: 16 * 1024 * 1204,
	// })
	// app.Use(cors.New(cors.ConfigDefault))

	return nil
}
