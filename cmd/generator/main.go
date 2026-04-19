package main

import (
	"context"
	"log"

	"kafka-pipeline/internal/generator"
	"kafka-pipeline/internal/kafka"
)

func main() {
	log.Println("Starting generator")
	producer := kafka.NewProducer([]string{"localhost:9092"}, "source")
	defer producer.Close()

	ctx := context.Background()
	total := 50000000
	log.Printf("Generating %d records\n", total)
	if err := generator.GenerateRecords(ctx, producer.Writer, total); err != nil {
		log.Fatal(err)
	}
	log.Println("Generation complete")
}
