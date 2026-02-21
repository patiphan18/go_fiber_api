package config

import (
	"os"
	"strconv"
	"time"
)

var JwtSecret = []byte(os.Getenv("JWT_SECRET"))

func JwtExpire() time.Duration {
	hour, _ := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOUR"))
	return time.Hour * time.Duration(hour)
}
