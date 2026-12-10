package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"southpark-messenger-api/adapters/http"
	"southpark-messenger-api/adapters/rabbitmq"
	"southpark-messenger-api/app"
)

func main() {
	for _, path := range []string{".env", "../.env"} {
		if err := godotenv.Load(path); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("Could not load %s: %v", path, err)
		}
	}

	port := requiredEnv("PORT")
	queue := requiredEnv("RABBITMQ_QUEUE")
	publisher := connectPublisher(requiredEnv("RABBITMQ_URL"), queue)
	defer publisher.Close()

	handler := httpadapter.NewHandler(app.NewSendMessageService(publisher))
	log.Printf("API listening on :%s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

func connectPublisher(url, queue string) *rabbitmq.Publisher {
	for {
		publisher, err := rabbitmq.NewPublisher(url, queue)
		if err == nil {
			return publisher
		}
		log.Printf("RabbitMQ unavailable (%v), retrying in 3 seconds", err)
		time.Sleep(3 * time.Second)
	}
}

func requiredEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("Required environment variable %s is missing or empty; set it in .env", name)
	}
	return value
}
