package model

import (
	"srv-promotion/global"
	"srv-promotion/proto/promotion_proto"
	"time"

	"gorm.io/gorm"
)

type Promotion struct {
	Id            uint32         `gorm:"column:id;type:int UNSIGNED;comment:特惠活动ID;primaryKey;not null;" json:"id"`                                // 特惠活动ID
	Title         string         `gorm:"column:title;type:varchar(80);comment:标题;not null;" json:"title"`                                          // 标题
	PromotionType int8           `gorm:"column:promotion_type;type:tinyint(1);comment:优惠类型 1-立减 2-折扣 3-满赠;not null;" json:"promotion_type"`        // 优惠类型 1-立减 2-折扣 3-满赠
	SendType      int8           `gorm:"column:send_type;type:tinyint(1);comment:适配业务 1-同城即日 2-跨省特快 3-大件物流;not null;" json:"send_type"`            // 适配业务 1-同城即日 2-跨省特快 3-大件物流
	StartTime     time.Time      `gorm:"column:start_time;type:datetime(3);comment:开始时间;not null;default:CURRENT_TIMESTAMP(3);" json:"start_time"` // 开始时间
	EndTime       time.Time      `gorm:"column:end_time;type:datetime(3);comment:结束时间;not null;default:CURRENT_TIMESTAMP(3);" json:"end_time"`     // 结束时间
	CreatedAt     time.Time      `gorm:"column:created_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);" json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;type:datetime(3);default:NULL;" json:"deleted_at"`
}

func (p *Promotion) TableName() string {
	return "promotion"
}

func (p *Promotion) PromotionCreate() error {
	return global.DB.Create(&p).Error
}

func (p *Promotion) PromotionListPage(page, pageSize int) (list []*promotion_proto.PromotionListPage, err error) {
	err = global.DB.Model(&p).Select("title,promotion_type,send_type,start_time,end_time").
		Scopes(Paginate(page, pageSize)).Find(&list).Error

	return
}
func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {

		if page <= 0 {
			page = 1
		}

		switch {
		case pageSize > 100:
			pageSize = 100
		case pageSize <= 0:
			pageSize = 10
		}

		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}
