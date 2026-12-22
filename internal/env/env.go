package env

import (
	"log"
	"os"
	"strconv"
)

func Get(key string, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	return val
}

func GetInt(key string, fallback int) int {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	intVal, err := strconv.Atoi(val)
	if err != nil {
		log.Printf("Error: %v. Using fallback for %s", err, key)
		return fallback
	}

	return intVal
}
