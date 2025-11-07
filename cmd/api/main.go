package main

import (
	"convert_audio/internal/adapters"
	"convert_audio/internal/domain"
	"convert_audio/internal/repository/postgres"
	"convert_audio/internal/services"
	"errors"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Carrega variáveis de ambiente do arquivo .env (desenvolvimento)
	_ = godotenv.Load()

	app := fiber.New(fiber.Config{
		BodyLimit:         100 * 1024 * 1024,
		StreamRequestBody: true,
	})

	// Inicialização do banco via repositório (DIP)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		host := os.Getenv("DB_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "5432"
		}
		user := os.Getenv("DB_USER")
		if user == "" {
			user = "root"
		}
		pass := os.Getenv("DB_PASSWORD")
		if pass == "" {
			pass = "root"
		}
		name := os.Getenv("DB_NAME")
		if name == "" {
			name = "monoliservice"
		}
		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC", host, user, pass, name, port)
	}

	fileRepo, err := postgres.NewPostgresFileRepository(dsn)
	if err != nil {
		panic(err)
	}

	// Inicializa RabbitMQ
	amqpURL := os.Getenv("RABBITMQ_URL")
	if amqpURL == "" {
		amqpURL = "amqp://root:root@localhost:5672/"
	}
	mqAdapter, err := services.NewRabbitMQService(amqpURL)
	if err != nil {
		panic(err)
	}

	// Injeção de dependências: storage com repo e mq
	var storage adapters.IStorageAdapter = services.NewLocalStorageService("./storage", fileRepo, mqAdapter)

	app.Post("/upload", func(c *fiber.Ctx) error {
		projectID := c.FormValue("projectId")
		projectName := c.FormValue("projectName")

		form, err := c.MultipartForm()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload inválido: multipart/form-data exigido"})
		}

		files := form.File["files"]
		if len(files) == 0 {
			files = form.File["files[]"]
		}

		count, err := storage.SaveFiles(projectID, projectName, files)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidProjectID) || errors.Is(err, domain.ErrInvalidProjectName) || errors.Is(err, domain.ErrNoFilesProvided) {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
			}
			var ie domain.InvalidExtensionError
			if errors.As(err, &ie) {
				return c.Status(fiber.StatusUnsupportedMediaType).JSON(fiber.Map{"error": ie.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "falha ao salvar arquivos: " + err.Error()})
		}

		return c.JSON(fiber.Map{
			"message": fmt.Sprintf("%d arquivos salvos com sucesso no projeto %s (%s)", count, projectName, projectID),
		})
	})

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}
	if err := app.Listen(":" + port); err != nil {
		panic(err)
	}
}
