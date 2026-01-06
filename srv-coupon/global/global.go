package global

import (
	"srv-coupon/config"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

var (
	Conf *config.AppCfg
	DB   *gorm.DB
	RDB  *redis.Client
)
