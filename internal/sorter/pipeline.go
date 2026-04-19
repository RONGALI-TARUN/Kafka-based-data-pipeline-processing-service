package sorter

import (
	"context"
	"kafka-pipeline/internal/kafka"
	"kafka-pipeline/internal/model"
)

func RunPipeline(ctx context.Context, sortType string, topicOut string, comparator func(a, b model.Record) bool) error {
	// For simplicity, assume chunking is done separately, here just merge
	// In full implementation, integrate chunking
	writer := kafka.NewProducer([]string{"localhost:9092"}, topicOut)
	defer writer.Close()

	// Assume numChunks is known or calculated
	numChunks := 100 // placeholder
	return MergeChunks(ctx, sortType, numChunks, writer, comparator)
}