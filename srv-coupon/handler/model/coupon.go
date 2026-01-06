package model

import (
	"srv-coupon/global"
	"time"

	"gorm.io/gorm"
)

type Coupon struct {
	Id         uint32         `gorm:"column:id;type:int UNSIGNED;comment:优惠券ID;primaryKey;not null;" json:"id"`                          // 优惠券ID
	Title      string         `gorm:"column:title;type:varchar(60);comment:标题;not null;" json:"title"`                                   // 标题
	Info       string         `gorm:"column:info;type:varchar(100);comment:使用规则;not null;" json:"info"`                                  // 使用规则
	CouponType int8           `gorm:"column:coupon_type;type:tinyint(1);comment:优惠类型 1-同城即日 2-跨省特快 3-大件物流;not null;" json:"coupon_type"` // 优惠类型 1-同城即日 2-跨省特快 3-大件物流
	CreatedAt  time.Time      `gorm:"column:created_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;type:datetime(3);default:NULL;" json:"deleted_at"`
}

func (c *Coupon) TableName() string {
	return "coupon"
}

func (c *Coupon) CouponCreate() error {
	return global.DB.Create(&c).Error
}

func (c *Coupon) CouponList() (list []*Coupon, err error) {
	err = global.DB.Find(&list).Error
	return
}
