package global

import (
	"srv-user/config"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

var (
	Conf *config.AppCfg
	DB   *gorm.DB
	RDB  *redis.Client
)
