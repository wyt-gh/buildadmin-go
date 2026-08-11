package dto

import "buildadmin-go/internal/pkg/validator"

type UserLevelParam struct {
	Name     string              `json:"name"`     // 等级名称
	Level    validator.FlexInt32 `json:"level"`    // 等级值
	Discount validator.FlexInt32 `json:"discount"` // 优惠力度
	Icon     string              `json:"icon"`     // 等级图标
	Remark   string              `json:"remark"`   // 备注
	Weigh    validator.FlexInt32 `json:"weigh"`    // 排序
	Status   validator.FlexInt32 `json:"status"`   // 状态:0=禁用,1=启用
}
