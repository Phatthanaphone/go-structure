package database

import (
	"fmt"
	"github.com/Phatthanaphone/go-structure/config"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type SqlLogger struct {
	logger.Interface
}

var openConnectionDB *gorm.DB
var err error

func PostgresConnection() (*gorm.DB, error) {
	myDSN := fmt.Sprintf("host=%v user=%v password=%v dbname=%v port=%v sslmode=disable TimeZone=Asia/Bangkok",
		config.Env("postgres.host"),
		config.Env("postgres.user"),
		config.Env("postgres.password"),
		config.Env("postgres.database"),
		config.Env("postgres.port"),
	)

	fmt.Println("CONNECTING_TO_POSTGRES_DB")
	openConnectionDB, err = gorm.Open(postgres.Open(myDSN), &gorm.Config{
		NowFunc: func() time.Time {
			ti, _ := time.LoadLocation("Asia/Bangkok")
			return time.Now().In(ti)
		},
	})
	if err != nil {
		log.Fatal("ERROR_PING_POSTGRES", err)
		return nil, err
	}
	fmt.Println("POSTGRES_CONNECTED")
	return openConnectionDB, nil
}
