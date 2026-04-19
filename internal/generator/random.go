package generator

import (
	"math/rand"
	"strings"
)

var continents = []string{"North America", "Asia", "South America", "Europe", "Africa", "Australia"}

func RandomName() string {
	length := rand.Intn(6) + 10
	var sb strings.Builder
	for i := 0; i < length; i++ {
		sb.WriteByte(byte(rand.Intn(26) + 'a'))
	}
	return sb.String()
}

func RandomAddress() string {
	length := rand.Intn(6) + 15
	var sb strings.Builder
	for i := 0; i < length; i++ {
		r := rand.Intn(3)
		if r == 0 {
			sb.WriteByte(byte(rand.Intn(26) + 'a'))
		} else if r == 1 {
			sb.WriteByte(byte(rand.Intn(10) + '0'))
		} else {
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

func RandomContinent() string {
	return continents[rand.Intn(len(continents))]
}