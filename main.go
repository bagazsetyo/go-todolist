package main

import (
	"database/sql"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
	"time"
)

type Activity struct {
	ID           int       `json:"id"`
	Title        string    `json:"title" validate:"required"`
	Category     string    `json:"category" validate:"required"`
	Description  string    `json:"description" validate:"required"`
	ActivityDate time.Time `json:"activity_date" validate:"required"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

func initDB() (*sql.DB, error) {
	dns := "postgresql://postgres.hnuhnhooknsapizlavll:[@YourPassword]@aws-1-ap-southeast-1.pooler.supabase.com:6543/postgres"
	db, err := sql.Open("postgres", dns)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func main() {
	db, err := initDB()
	if err != nil {
		panic(err)
	}

	defer db.Close()

	app := fiber.New()
	validate := validator.New()

	app.Get("/activities", func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT ID, title, category, description, activity_date, status, created_at FROM activities")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
		}
		defer rows.Close()

		var activities []Activity
		for rows.Next() {
			var activity Activity
			if err := rows.Scan(&activity.ID, &activity.Title, &activity.Category, &activity.Description, &activity.ActivityDate, &activity.Status, &activity.CreatedAt); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
			}
			activities = append(activities, activity)
		}

		return c.JSON(activities)
	})

	app.Post("/activities", func(c *fiber.Ctx) error {
		var activity Activity
		err := c.BodyParser(&activity)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
		}

		err = validate.Struct(activity)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
		}

		err = db.QueryRow("INSERT INTO activities (title, category, description, activity_date, status, created_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id", activity.Title, activity.Category, activity.Description, activity.ActivityDate, activity.Status, time.Now()).Scan(&activity.ID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(activity)
	})

	app.Put("/activities/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var activity Activity

		err := c.BodyParser(&activity)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
		}

		err = validate.Struct(activity)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
		}

		sqlStatement := "UPDATE activities SET title=$1, category=$2, description=$3, activity_date=$4, status=$5 WHERE id=$6"
		_, err = db.Exec(sqlStatement, activity.Title, activity.Category, activity.Description, activity.ActivityDate, activity.Status, id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
		}

		return c.JSON(fiber.Map{"message": "Activity updated successfully"})
	})

	app.Delete("/activities/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		sqlStatement := "DELETE FROM activities WHERE id=$1"
		_, err := db.Exec(sqlStatement, id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
		}

		return c.JSON(fiber.Map{"message": "Activity deleted successfully"})
	})

	app.Listen(":8080")
}
