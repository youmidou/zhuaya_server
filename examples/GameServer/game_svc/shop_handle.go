package game_svc

import (
	"context"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

type ShopHandle struct {
	component.Base
	app pitaya.Pitaya
}

func NewShopHandle(app pitaya.Pitaya) *ShopHandle {
	t := &ShopHandle{app: app}
	return t

}

// 支付 充值
func (t *ShopHandle) Pay(ctx context.Context, req *pb.Net_Game_Entry_LoginReq) (*pb.Net_Game_Entry_LoginRet, error) {

	return &pb.Net_Game_Entry_LoginRet{}, nil
}

// 获取商店信息
func (t *ShopHandle) GetShopInfo(ctx context.Context, req *pb.Net_Game_Entry_LoginReq) (*pb.Net_Game_Entry_LoginRet, error) {

	return &pb.Net_Game_Entry_LoginRet{}, nil
}

// 购买物品
func (t *ShopHandle) BuyItem(ctx context.Context, req *pb.Net_Game_Entry_LoginReq) (*pb.Net_Game_Entry_LoginRet, error) {

	return &pb.Net_Game_Entry_LoginRet{}, nil
}
