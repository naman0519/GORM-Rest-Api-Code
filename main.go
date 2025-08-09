package main

// log for error logging
// fiber/v2 — Go ka ek fast web framework, jo HTTP server banata hai
// gorm.io/driver/postgres — PostgreSQL ke liye GORM ka driver
// // gorm.io/gorm — GORM ORM library, jo SQL queries simple karta hai
import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// User model
type User struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Name  string `json:"name"`
	Email string `json:"email" gorm:"uniqueIndex"`
}

var db *gorm.DB
var err error

func initDatabase() {
	dsn := "host=localhost user=postgres password=root dbname=golang_demo port=5432 sslmode=disable"
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	err = db.AutoMigrate(&User{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
}

func main() {
	app := fiber.New()

	initDatabase()

	// main() function me Fiber server start karte hain
	// app := fiber.New() se server create hota hai
	// initDatabase() call karke DB setup hota hai
	// HTTP routes define karte hain:
	// GET /users → sab users ko list karta hai
	// GET /users/:id → ek user deta hai ID ke basis pe
	// POST /users → naya user create karta hai
	// PUT /users/:id → user update karta hai
	// DELETE /users/:id → user delete karta hai
	// app.Listen(":3000") se server port 3000 pe chalu hota hai

	// Routes
	app.Get("/users", getUsers)
	app.Get("/users/:id", getUser)
	app.Post("/users", createUser)
	app.Put("/users/:id", updateUser)
	app.Delete("/users/:id", deleteUser)

	log.Fatal(app.Listen(":3000"))
}

// Handlers

func getUsers(c *fiber.Ctx) error {
	var users []User // Sabhi users database se laata hai aur JSON me return karta hai
	db.Find(&users)
	return c.JSON(users)
}

func getUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user User //URL se id nikalta hai, database se user find karta hai Agar user nahi mila to 404 error deta hai
	result := db.First(&user, id)
	if result.Error != nil {
		return fiber.ErrNotFound
	}
	return c.JSON(user)
}

// Request body (JSON) parse karke naya user banata hai
// Agar input valid nahi to 400 error deta hai Agar DB me insert error hua to 500 error deta hai, Successful insert par JSON me user return karta hai
func createUser(c *fiber.Ctx) error {
	user := new(User)
	if err := c.BodyParser(user); err != nil {
		return fiber.ErrBadRequest
	}
	result := db.Create(&user)
	if result.Error != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(user)
}

func updateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user User
	result := db.First(&user, id)
	if result.Error != nil {
		return fiber.ErrNotFound
	}

	if err := c.BodyParser(&user); err != nil {
		return fiber.ErrBadRequest
	}
	db.Save(&user)
	return c.JSON(user)
}

func deleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	result := db.Delete(&User{}, id)
	if result.Error != nil {
		return fiber.ErrInternalServerError
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// PLEASE NOTE

//This code is a basic REST API server that performs CRUD operations for users.

//The Fiber server receives HTTP requests and processes them in handlers.

//GORM manages the PostgreSQL database operations behind the scenes.

//It sends and receives data to/from the client in JSON format.
