package admin_handle

import (
	"context"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pb_admin"
)

func NewAdminHandle(app pitaya.Pitaya) *AdminHandle {
	return &AdminHandle{app: app}
}

type AdminHandle struct {
	component.Base
	app pitaya.Pitaya
}

func (t *AdminHandle) Init() {

}

// 内部接收消息
func (t *AdminHandle) InternalReceivingMessage(ctx context.Context, req *pb_admin.Net_Admin_UserAddCurrencyReq) (*pb_admin.Net_Admin_UserAddCurrencyRet, error) {
	//InternalMessageProcessing
	resp := &pb_admin.Net_Admin_UserAddCurrencyRet{}
	return resp, nil
}
