package main

import (
	"fmt"
	"os"

	"github.com/berrybytes/01cloud-status/pkg/v1/controller"
	"github.com/berrybytes/01cloud-status/pkg/v1/repository"
	"github.com/berrybytes/01cloud-status/pkg/v1/service"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		logrus.Fatal("Error loading .env file")
	}

	// db
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"))

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Can't connect to db: ", err)
	}

	err = repository.AutoMigrate(db)
	if err != nil {
		logrus.Fatal("Can't auto migrate: ", err)
	}

	repo := repository.NewRepository(db)

	client, err := service.CreateClient()
	if err != nil {
		logrus.Fatal("Can't create client: ", err)
	}

	server, err := controller.NewServer(service.NewService(client, repo), repo)
	if err != nil {
		logrus.Fatal("Can't create server: ", err)
	}

	err = server.Start(os.Getenv("PORT"))
	if err != nil {
		logrus.Fatal("Can't start server: ", err)
	}
}

//admin.test
