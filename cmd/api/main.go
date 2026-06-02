package main

import (
	"go-articles/internal/article"
	"go-articles/internal/config"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"

	"log"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize database connection
	db := config.ConnectDatabase()

	// Auto-migrate the Article model
	db.AutoMigrate(&article.Article{})

	// dependancy injection
	repo := article.NewArticleRepository(db)
	svc := article.NewArticleService(repo)
	hdl := article.NewArticleHandler(svc)

	// init echo framework
	e := echo.New()

	// routing definition
	e.GET("api/articles", hdl.GetAll)
	e.GET("api/articles/:id", hdl.GetByID)

	// start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "7860"
	}

	e.Logger.Fatal(e.Start(port))
}
