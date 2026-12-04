package helpers

import (
	"log"
	"os"
	"strings"
)

func ReadInput(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal("Error reading input file", err)
	}
	return strings.TrimSpace(string(data))
}
