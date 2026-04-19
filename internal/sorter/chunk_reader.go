package sorter

import (
	"context"
	"kafka-pipeline/internal/kafka"
	"kafka-pipeline/internal/model"
)

func ReadChunk(ctx context.Context, consumer *kafka.Consumer, chunkSize int) ([]model.Record, error) {
	var records []model.Record
	for len(records) < chunkSize {
		msg, err := consumer.ReadMessage(ctx)
		if err != nil {
			return records, err
		}
		record := model.ParseCSV(string(msg.Value))
		records = append(records, record)
	}
	return records, nil
}