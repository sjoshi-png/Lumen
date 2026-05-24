package controller

import (
	"asthma-clinic/configuration"
	"asthma-clinic/middleware"
	"asthma-clinic/models"
	"context"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// In-memory user store for local-session mode (when no Postgres is configured)
var memUsers = struct {
	sync.RWMutex
	byEmail map[string]models.User
	hashes  map[string]string // email -> bcrypt password hash
	nextID  int
}{
	byEmail: make(map[string]models.User),
	hashes:  make(map[string]string),
	nextID:  1,
}

func hasDB() bool {
	return configuration.DB != nil
}

func Register(c *fiber.Ctx) error {
	var body models.RegisterRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))

	if body.Name == "" || body.Email == "" || body.Password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Name, email and password are required"})
	}
	if len(body.Password) < 6 {
		return c.Status(400).JSON(fiber.Map{"error": "Password must be at least 6 characters"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
	}

	// -------- Local-session mode (no Postgres) --------
	if !hasDB() {
		memUsers.Lock()
		if _, exists := memUsers.byEmail[body.Email]; exists {
			memUsers.Unlock()
			return c.Status(409).JSON(fiber.Map{"error": "Email already registered"})
		}
		id := memUsers.nextID
		memUsers.nextID++
		user := models.User{
			ID:        id,
			Name:      body.Name,
			Email:     body.Email,
			CreatedAt: time.Now(),
		}
		memUsers.byEmail[body.Email] = user
		memUsers.hashes[body.Email] = string(hash)
		memUsers.Unlock()

		token, err := middleware.GenerateToken(id, body.Email, body.Name)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
		}
		return c.Status(201).JSON(models.AuthResponse{Token: token, User: user})
	}

	// -------- Postgres mode --------
	var exists bool
	err = configuration.DB.QueryRow(context.Background(),
		`SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, body.Email,
	).Scan(&exists)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}
	if exists {
		return c.Status(409).JSON(fiber.Map{"error": "Email already registered"})
	}

	var id int
	err = configuration.DB.QueryRow(context.Background(),
		`INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id`,
		body.Name, body.Email, string(hash),
	).Scan(&id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	token, err := middleware.GenerateToken(id, body.Email, body.Name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.Status(201).JSON(models.AuthResponse{
		Token: token,
		User:  models.User{ID: id, Name: body.Name, Email: body.Email, CreatedAt: time.Now()},
	})
}

func Login(c *fiber.Ctx) error {
	var body models.LoginRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))

	// -------- Local-session mode --------
	if !hasDB() {
		memUsers.RLock()
		user, ok := memUsers.byEmail[body.Email]
		hash := memUsers.hashes[body.Email]
		memUsers.RUnlock()
		if !ok {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)); err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
		}
		token, err := middleware.GenerateToken(user.ID, user.Email, user.Name)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
		}
		return c.JSON(models.AuthResponse{Token: token, User: user})
	}

	// -------- Postgres mode --------
	var user models.User
	err := configuration.DB.QueryRow(context.Background(),
		`SELECT id, name, email, password, created_at FROM users WHERE email=$1`,
		body.Email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}
	token, err := middleware.GenerateToken(user.ID, user.Email, user.Name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}
	user.Password = ""
	return c.JSON(models.AuthResponse{Token: token, User: user})
}

func GetMe(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)
	emailVal, _ := c.Locals("email").(string)
	nameVal, _ := c.Locals("name").(string)

	// -------- Local-session mode --------
	if !hasDB() {
		memUsers.RLock()
		u, ok := memUsers.byEmail[emailVal]
		memUsers.RUnlock()
		if ok {
			return c.JSON(u)
		}
		// Fallback: build from JWT claims
		return c.JSON(models.User{
			ID:        userID,
			Name:      nameVal,
			Email:     emailVal,
			CreatedAt: time.Now(),
		})
	}

	// -------- Postgres mode --------
	var user models.User
	err := configuration.DB.QueryRow(context.Background(),
		`SELECT id, name, email, created_at FROM users WHERE id=$1`, userID,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}
	return c.JSON(user)
}
