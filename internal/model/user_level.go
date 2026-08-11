package model

// UserLevel 会员等级表
type UserLevel struct {
	ID         int64  `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement:true;comment:ID" json:"id"`                  // ID
	Name       string `gorm:"column:name;default:'';type:varchar(50);not null;comment:等级名称" json:"name"`                          // 等级名称
	Level      int32  `gorm:"column:level;type:int;not null;uniqueIndex:uk_user_level_level,priority:1;comment:等级值" json:"level"` // 等级值
	Discount   int32  `gorm:"column:discount;type:int;not null;default:100;comment:优惠力度" json:"discount"`                         // 优惠力度
	Icon       string `gorm:"column:icon;type:varchar(255);comment:等级图标" json:"icon"`                                             // 等级图标
	Remark     string `gorm:"column:remark;type:text;comment:备注" json:"remark"`                                                   // 备注
	Weigh      int32  `gorm:"column:weigh;default:0;type:int;not null;comment:排序" json:"weigh"`                                   // 排序
	Status     int32  `gorm:"column:status;type:tinyint;not null;default:1;comment:状态:0=禁用,1=启用" json:"status"`                   // 状态:0=禁用,1=启用
	CreateTime int64  `gorm:"column:create_time;type:bigint;not null;comment:创建时间" json:"create_time"`                            // 创建时间
	UpdateTime int64  `gorm:"column:update_time;type:bigint;not null;comment:更新时间" json:"update_time"`                            // 更新时间
}
