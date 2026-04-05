package config

import "os"

func GetSecretKey() string {
	return os.Getenv("mySecretKey")
}
