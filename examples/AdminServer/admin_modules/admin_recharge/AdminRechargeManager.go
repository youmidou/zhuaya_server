package admin_recharge

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

/*
	管理员->充值管理器 AdminRechargeManager

author:yh 2025.08.13
规则:
1:;
2::
*/
func NewAdminRechargeManager(app pitaya.Pitaya) *AdminRechargeManager {
	t := &AdminRechargeManager{app: app}
	return t
}

type AdminRechargeManager struct {
	modules.Base
	app pitaya.Pitaya
}
