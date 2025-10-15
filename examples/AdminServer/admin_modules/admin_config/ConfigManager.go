package admin_config

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
)

/*
	游戏服务器配置管理器-接口

规则：
1:；
2:；
*/
type AdminConfigManager interface {
	interfaces.Module
	//AddUser(ctx context.Context)
}

func NewAdminConfigManager(app pitaya.Pitaya) AdminConfigManager {

	return &AdminConfigManagerImpl{app: app}
}

/*
	游戏服务器配置管理器

规则：
1:；
2:；
*/
type AdminConfigManagerImpl struct {
	modules.Base
	app pitaya.Pitaya
}

func (t *AdminConfigManagerImpl) Init() error {

	return nil
}
