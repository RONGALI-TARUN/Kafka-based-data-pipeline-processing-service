package sorter

import (
	"kafka-pipeline/internal/model"
)

type HeapItem struct {
	record model.Record
	file   int
}

type MinHeap struct {
	items     []HeapItem
	comparator func(a, b model.Record) bool
}

func (h MinHeap) Len() int { return len(h.items) }
func (h MinHeap) Less(i, j int) bool { return h.comparator(h.items[i].record, h.items[j].record) }
func (h MinHeap) Swap(i, j int) { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h *MinHeap) Push(x interface{}) { h.items = append(h.items, x.(HeapItem)) }
func (h *MinHeap) Pop() interface{} {
	old := h.items
	n := len(old)
	item := old[n-1]
	h.items = old[0 : n-1]
	return item
}