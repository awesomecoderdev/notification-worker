package env

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func Load() error {
	// only load local .env if file exists
	if _, err := os.Stat(".env"); err == nil {
		log.Println("✅ Loading .env file")
		_ = godotenv.Load()
	} else {
		log.Println("⚠️ No .env file (using system env)")
	}
	return nil
}

type env interface {
	~string | ~int | ~bool
}

func Get[T env](key string, def T) T {
	value, exists := os.LookupEnv(key)
	if !exists {
		return def
	}

	switch any(def).(type) {

	case string:
		return any(value).(T)

	case int:
		i, err := strconv.Atoi(value)
		if err != nil {
			return def
		}
		return any(i).(T)

	case bool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return def
		}
		return any(b).(T)
	}

	return def
}
