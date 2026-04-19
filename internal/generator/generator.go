package generator

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/segmentio/kafka-go"
	"kafka-pipeline/internal/model"
)

func GenerateRecords(ctx context.Context, writer *kafka.Writer, total int) error {
	fmt.Println("Starting record generation")
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < total; i++ {
		record := model.Record{
			ID:        rand.Int31(),
			Name:      RandomName(),
			Address:   RandomAddress(),
			Continent: RandomContinent(),
		}
		csv := record.ToCSV()
		if err := writer.WriteMessages(ctx, kafka.Message{Value: []byte(csv)}); err != nil {
			fmt.Printf("Error sending message: %v\n", err)
			return err
		}
		if i%1000000 == 0 {
			fmt.Printf("Generated %d records\n", i)
		}
	}
	return nil
}