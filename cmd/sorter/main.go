package main

import (
	"context"
	"log"
	"kafka-pipeline/internal/sorter"
)

func main() {
	ctx := context.Background()

	// Run pipelines sequentially
	if err := sorter.RunPipeline(ctx, "id", "id", sorter.CompareByID); err != nil {
		log.Fatal(err)
	}
	if err := sorter.RunPipeline(ctx, "name", "name", sorter.CompareByName); err != nil {
		log.Fatal(err)
	}
	if err := sorter.RunPipeline(ctx, "continent", "continent", sorter.CompareByContinent); err != nil {
		log.Fatal(err)
	}

	log.Println("Sorting complete")
}
