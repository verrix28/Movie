package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Movie struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Director string  `json:"director"`
	Year     int     `json:"year"`
	Rating   float64 `json:"rating"`
	Watched  bool    `json:"watched"`
}

var pool *pgxpool.Pool

func GetMovies(c *fiber.Ctx) error {
	rows, err := pool.Query(context.Background(), `SELECT id, title, director, year, rating, watched FROM movies ORDER BY id`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	movies := []Movie{}
	for rows.Next() {
		var m Movie
		rows.Scan(&m.ID, &m.Title, &m.Director, &m.Year, &m.Rating, &m.Watched)
		movies = append(movies, m)
	}
	return c.JSON(movies)
}

func GetMovie(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var m Movie
	err := pool.QueryRow(context.Background(), `SELECT id, title, director, year, rating, watched FROM movies WHERE id=$1`, id).
		Scan(&m.ID, &m.Title, &m.Director, &m.Year, &m.Rating, &m.Watched)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "movie not found"})
	}
	return c.JSON(m)
}

func CreateMovie(c *fiber.Ctx) error {
	var m Movie
	if err := c.BodyParser(&m); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := pool.QueryRow(context.Background(),
		`INSERT INTO movies (title, director, year, rating, watched) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		m.Title, m.Director, m.Year, m.Rating, m.Watched).Scan(&m.ID)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(m)
}

func UpdateMovie(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var m Movie
	if err := c.BodyParser(&m); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := pool.QueryRow(context.Background(),
		`UPDATE movies SET title=$1, director=$2, year=$3, rating=$4, watched=$5 WHERE id=$6 
		 RETURNING id, title, director, year, rating, watched`,
		m.Title, m.Director, m.Year, m.Rating, m.Watched, id).
		Scan(&m.ID, &m.Title, &m.Director, &m.Year, &m.Rating, &m.Watched)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "movie not found"})
	}
	return c.JSON(m)
}

func PatchMovie(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var body map[string]interface{}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	query := `UPDATE movies SET id=$1`
	args := []interface{}{id}
	argIdx := 2

	if val, ok := body["title"]; ok {
		query += `, title=$` + strconv.Itoa(argIdx)
		args = append(args, val)
		argIdx++
	}
	if val, ok := body["director"]; ok {
		query += `, director=$` + strconv.Itoa(argIdx)
		args = append(args, val)
		argIdx++
	}
	if val, ok := body["year"]; ok {
		query += `, year=$` + strconv.Itoa(argIdx)
		args = append(args, val)
		argIdx++
	}
	if val, ok := body["rating"]; ok {
		query += `, rating=$` + strconv.Itoa(argIdx)
		args = append(args, val)
		argIdx++
	}
	if val, ok := body["watched"]; ok {
		query += `, watched=$` + strconv.Itoa(argIdx)
		args = append(args, val)
		argIdx++
	}

	query += ` WHERE id=$1 RETURNING id, title, director, year, rating, watched`

	var m Movie
	err := pool.QueryRow(context.Background(), query, args...).
		Scan(&m.ID, &m.Title, &m.Director, &m.Year, &m.Rating, &m.Watched)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "movie not found"})
	}
	return c.JSON(m)
}

func DeleteMovie(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	res, err := pool.Exec(context.Background(), `DELETE FROM movies WHERE id=$1`, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if res.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "movie not found"})
	}
	return c.SendStatus(204)
}

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@db:5432/movie_catalog?sslmode=disable"
	}

	var err error
	pool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("DB error: ", err)
	}
	defer pool.Close()

	app := fiber.New()

	app.Get("/movies", GetMovies)
	app.Get("/movies/:id", GetMovie)
	app.Post("/movies", CreateMovie)
	app.Put("/movies/:id", UpdateMovie)
	app.Patch("/movies/:id", PatchMovie)
	app.Delete("/movies/:id", DeleteMovie)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Println("Server started on port " + port)
	log.Fatal(app.Listen(":" + port))
}
