package model

import (
	"srv-user/global"
	"time"

	"gorm.io/gorm"
)

type User struct {
	Id        uint32         `gorm:"column:id;type:int UNSIGNED;comment:用户ID;primaryKey;not null;" json:"id"` // 用户ID
	Mobile    string         `gorm:"column:mobile;type:char(11);comment:账号;not null;" json:"mobile"`          // 账号
	Password  string         `gorm:"column:password;type:char(32);comment:密码;not null;" json:"password"`      // 密码
	Name      string         `gorm:"column:name;type:varchar(30);comment:名字;not null;" json:"name"`           // 名字
	Address   string         `gorm:"column:address;type:varchar(100);comment:地址;not null;" json:"address"`    // 地址
	CreatedAt time.Time      `gorm:"column:created_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:datetime(3);default:NULL;" json:"deleted_at"`
}

func (u *User) TableName() string {
	return "user"
}

func (u *User) UserCreate() error {
	return global.DB.Create(&u).Error
}

func (u *User) UserLogin(mobile string) error {
	return global.DB.Where("mobile = ?", mobile).Find(&u).Error
}
