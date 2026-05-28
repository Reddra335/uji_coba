package main

import (
	"golang_login/database"
	"golang_login/handlers"
	"golang_login/middleware"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"
)

func main() {
	// Inisialisasi database
	database.InitDB()

	// Setup template engine
	engine := html.New("./views", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	store := session.New()
	auth := handlers.NewAuthHandler(store)

	// Routes publik
	app.Get("/register", auth.ShowRegister)
	app.Post("/register", auth.Register)
	app.Get("/login", auth.ShowLogin)
	app.Post("/login", auth.Login)

	app.Get("/beranda", middleware.AuthRequired(store), auth.Beranda)
	app.Post("/logout", auth.Logout)

	log.Fatal(app.Listen(":3000"))
}
