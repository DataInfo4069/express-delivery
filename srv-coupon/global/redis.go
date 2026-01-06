package global

import (
	"context"
	"log"

	"github.com/go-redis/redis/v8"
)

func InitRedis() {
	r := Conf.Redis
	RDB = redis.NewClient(&redis.Options{
		Addr:     r.Addr,
		Password: r.Password, // no password set
		DB:       r.DB,       // use default DB
	})

	err := RDB.Ping(context.Background()).Err()
	if err != nil {
		panic(err)
	}
	log.Printf("redis init success")

}
