package model

import (
	"srv-shipping_order/global"
	"time"

	"gorm.io/gorm"
)

type ShippingOrder struct {
	Id              uint32         `gorm:"column:id;type:int UNSIGNED;comment:寄件订单ID;primaryKey;not null;" json:"id"`               // 寄件订单ID
	OrderUid        string         `gorm:"column:order_uid;type:char(32);comment:唯一订单号;not null;" json:"order_uid"`                 // 唯一订单号
	CreateUserId    int32          `gorm:"column:create_user_id;type:int;comment:寄件用户ID;not null;" json:"create_user_id"`           // 寄件用户ID
	SendUserId      int32          `gorm:"column:send_user_id;type:int;comment:收件用户ID;not null;" json:"send_user_id"`               // 收件用户ID
	StartingAddress string         `gorm:"column:starting_address;type:varchar(100);comment:寄出地;not null;" json:"starting_address"` // 寄出地
	EndAddress      string         `gorm:"column:end_address;type:varchar(100);comment:收件地;not null;" json:"end_address"`           // 收件地
	CreatedAt       time.Time      `gorm:"column:created_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"column:deleted_at;type:datetime(3);default:NULL;" json:"deleted_at"`
}

func (o *ShippingOrder) TableName() string {
	return "shipping_order"
}

func (o *ShippingOrder) ShippingOrderCreate() error {
	return global.DB.Create(&o).Error
}
