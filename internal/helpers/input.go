package helpers

import (
	"log"
	"os"
)

func ReadInput(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal("Error reading input file", err)
	}
	return string(data)
}
