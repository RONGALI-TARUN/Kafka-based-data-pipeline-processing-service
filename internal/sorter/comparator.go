package sorter

import (
	"kafka-pipeline/internal/model"
)

func CompareByID(a, b model.Record) bool {
	return a.ID < b.ID
}

func CompareByName(a, b model.Record) bool {
	return a.Name < b.Name
}

func CompareByContinent(a, b model.Record) bool {
	return a.Continent < b.Continent
}