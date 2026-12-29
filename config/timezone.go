package config

import (
	"log"
	"time"
	_ "time/tzdata"
)

func init() {
	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		log.Fatal("ERROR_LOADING_TIMEZONE", err)
	}
	time.Local = location
}
