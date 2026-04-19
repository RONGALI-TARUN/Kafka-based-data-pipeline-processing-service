package sorter

import (
	"bufio"
	"container/heap"
	"context"
	"fmt"
	"os"
	"kafka-pipeline/internal/kafka"
	"kafka-pipeline/internal/model"
)

func MergeChunks(ctx context.Context, sortType string, numChunks int, writer *kafka.Producer, comparator func(a, b model.Record) bool) error {
	h := &MinHeap{comparator: comparator}
	files := make([]*os.File, numChunks)
	readers := make([]*bufio.Reader, numChunks)

	for i := 0; i < numChunks; i++ {
		filename := fmt.Sprintf("%schunk_%s_%d.csv", TMP_DIR, sortType, i)
		file, err := os.Open(filename)
		if err != nil {
			return err
		}
		files[i] = file
		readers[i] = bufio.NewReader(file)
		line, err := readers[i].ReadString('\n')
		if err == nil {
			record := model.ParseCSV(line[:len(line)-1])
			heap.Push(h, HeapItem{record, i})
		}
	}

	for h.Len() > 0 {
		item := heap.Pop(h).(HeapItem)
		err := writer.SendMessage(ctx, item.record.ToCSV())
		if err != nil {
			return err
		}
		line, err := readers[item.file].ReadString('\n')
		if err == nil {
			record := model.ParseCSV(line[:len(line)-1])
			heap.Push(h, HeapItem{record, item.file})
		}
	}

	for _, f := range files {
		f.Close()
		os.Remove(f.Name())
	}
	return nil
}