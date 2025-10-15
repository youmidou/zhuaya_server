package game_svc

import (
	"context"
	"ricebean/examples/GameServer/game_modules/game_activity"
	"ricebean/examples/GameServer/game_modules/game_user"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pb_admin"
)

type AdminHandle struct {
	component.Base
	app pitaya.Pitaya

	UserManager     game_user.GameUserManager
	activityManager game_activity.ActivityManager
}

func NewAdminHandle(app pitaya.Pitaya) *AdminHandle {
	t := &AdminHandle{app: app}
	return t

}
func (t *AdminHandle) Init() {

	t.UserManager = t.app.GetModule(_def.GameUserManager).(game_user.GameUserManager)
	t.activityManager = t.app.GetModule(_def.AdminManager).(game_activity.ActivityManager)
}

/*
// 添加金币
func (t *AdminHandle) AddCoins(ctx context.Context) error {

	return nil
}*/

// 用户添加货币
func (t *AdminHandle) UserAddCurrency(ctx context.Context, req *pb_admin.Net_Admin_UserAddCurrencyReq) (*pb_admin.Net_Admin_UserAddCurrencyRet, error) {

	resp := &pb_admin.Net_Admin_UserAddCurrencyRet{}
	return resp, nil
}
