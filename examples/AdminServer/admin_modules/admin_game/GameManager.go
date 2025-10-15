package admin_game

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
func NewGameManager(app pitaya.Pitaya) *GameManager {
	t := &GameManager{app: app}
	return t
}

type GameManager struct {
	modules.Base
	app pitaya.Pitaya
}

func (t *GameManager) Init() error {

	return nil
}
