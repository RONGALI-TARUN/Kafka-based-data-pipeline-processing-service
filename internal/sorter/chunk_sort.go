package sorter

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"kafka-pipeline/internal/model"
)

func SortChunk(records []model.Record, comparator func(a, b model.Record) bool) {
	sort.Slice(records, func(i, j int) bool {
		return comparator(records[i], records[j])
	})
}

func WriteChunk(records []model.Record, sortType string, index int) error {
	filename := fmt.Sprintf("%schunk_%s_%d.csv", TMP_DIR, sortType, index)
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	for _, r := range records {
		writer.WriteString(r.ToCSV() + "\n")
	}
	return writer.Flush()
}