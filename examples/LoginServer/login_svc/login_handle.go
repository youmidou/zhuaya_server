package login_svc

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
)

func NewLoginHandle(app pitaya.Pitaya) *LoginHandle {
	return &LoginHandle{app: app}
}

type LoginHandle struct {
	component.Base
	app pitaya.Pitaya
}

func (t *LoginHandle) Init() {

}

// 内部接收消息
func (t *LoginHandle) InternalReceivingMessage() {
	//InternalMessageProcessing
}
