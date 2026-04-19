package model

import (
	"strconv"
	"strings"
)

type Record struct {
	ID        int32
	Name      string
	Address   string
	Continent string
}

func (r Record) ToCSV() string {
	return strconv.Itoa(int(r.ID)) + "," + r.Name + "," + r.Address + "," + r.Continent
}

func ParseCSV(s string) Record {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		panic("Invalid CSV")
	}
	id, _ := strconv.ParseInt(parts[0], 10, 32)
	return Record{int32(id), parts[1], parts[2], parts[3]}
}