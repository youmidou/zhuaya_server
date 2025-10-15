package admin_login

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

/*
	代理登录模块

规则：
1:；
2:；
*/
func NewLoginManager(app pitaya.Pitaya) *LoginManager {
	t := &LoginManager{app: app}
	return t
}

type LoginManager struct {
	modules.Base
	app pitaya.Pitaya
}
