package handlers

import (
	"database/sql"
	"golang_login/database"

	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	Store *session.Store
}

func NewAuthHandler(store *session.Store) *AuthHandler {
	return &AuthHandler{Store: store}
}

// GET /register
func (h *AuthHandler) ShowRegister(c *fiber.Ctx) error {
	return c.Render("register", fiber.Map{})
}

// POST /register
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	if email == "" || password == "" {
		return c.Render("register", fiber.Map{
			"Error": "Email dan password harus diisi",
		})
	}

	// Cek email 
	var exists int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&exists)
	if err != nil {
		log.Println(err)
		return c.Render("register", fiber.Map{
			"Error": "Terjadi kesalahan server",
		})
	}
	if exists > 0 {
		return c.Render("register", fiber.Map{
			"Error": "Email sudah terdaftar",
		})
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.Render("register", fiber.Map{
			"Error": "Gagal mengenkripsi password",
		})
	}

	_, err = database.DB.Exec("INSERT INTO users (email, password) VALUES (?, ?)", email, string(hashedPassword))
	if err != nil {
		return c.Render("register", fiber.Map{
			"Error": "Gagal mendaftar, coba lagi",
		})
	}

	// Redirect ke login dengan pesan sukses
	return c.Redirect("/login?registered=1")
}

// GET /login
func (h *AuthHandler) ShowLogin(c *fiber.Ctx) error {
	registered := c.Query("registered")
	return c.Render("login", fiber.Map{
		"Success": registered != "",
	})
}

// POST /login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	if email == "" || password == "" {
		return c.Render("login", fiber.Map{
			"Error": "Email dan password harus diisi",
		})
	}

	// Cari user
	var userID int
	var hashedPassword string
	err := database.DB.QueryRow("SELECT id, password FROM users WHERE email = ?", email).Scan(&userID, &hashedPassword)
	if err == sql.ErrNoRows {
		return c.Render("login", fiber.Map{
			"Error": "Email atau password salah",
		})
	} else if err != nil {
		log.Println(err)
		return c.Render("login", fiber.Map{
			"Error": "Terjadi kesalahan server",
		})
	}

	// Cek password
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return c.Render("login", fiber.Map{
			"Error": "Email atau password salah",
		})
	}

	// Buat session
	sess, err := h.Store.Get(c)
	if err != nil {
		return c.Render("login", fiber.Map{
			"Error": "Gagal membuat session",
		})
	}

	sess.Set("user_id", userID)
	sess.Set("email", email)
	if err := sess.Save(); err != nil {
		return c.Render("login", fiber.Map{
			"Error": "Gagal menyimpan session",
		})
	}

	return c.Redirect("/beranda")
}

// GET /beranda
func (h *AuthHandler) Beranda(c *fiber.Ctx) error {
	// Middleware AuthRequired sudah memastikan login
	userID := c.Locals("user_id")
	email := c.Locals("email")
	return c.Render("beranda", fiber.Map{
		"UserID": userID,
		"Email":  email,
	})
}

// POST /logout (atau GET)
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	sess, err := h.Store.Get(c)
	if err != nil {
		return c.Redirect("/login")
	}
	sess.Destroy()
	return c.Redirect("/login")
}
