package main

import (
	"errors"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	fiberRecover "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/ybahtiarz/simtlhp-service/internal/database"
	"github.com/ybahtiarz/simtlhp-service/internal/lhp"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			status := fiber.StatusInternalServerError
			message := "terjadi kesalahan pada server"

			var fe *fiber.Error
			if errors.As(err, &fe) {
				status, message = fe.Code, fe.Message
			}

			return c.Status(status).JSON(fiber.Map{
				"success": false,
				"message": message,
			})
		},
	})

	app.Use(fiberRecover.New(fiberRecover.Config{EnableStackTrace: true}))

	db, err := database.NewSQLiteDB(os.Getenv("DATABASE_FILE"))
	if err != nil {
		log.Fatal(err)
	}

	lhpRepo := lhp.NewRepository(db)
	lhpService := lhp.NewService(lhpRepo)
	lhpHandler := lhp.NewHandler(lhpService)

	lhpHandler.RegisterRoutes(app)

	log.Println("Server running on port :3000")
	log.Fatal(app.Listen(":3000"))
}
