package game_svc

import (
	"context"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

type RankHandle struct {
	component.Base
	app pitaya.Pitaya
}

func NewRankHandle(app pitaya.Pitaya) *RankHandle {
	t := &RankHandle{app: app}
	return t

}

// 支付 充值
func (t *RankHandle) Pay(ctx context.Context, req *pb.Net_Game_Entry_LoginReq) (*pb.Net_Game_Entry_LoginRet, error) {

	return &pb.Net_Game_Entry_LoginRet{}, nil
}

// 获取商店信息
func (t *RankHandle) GetShopInfo(ctx context.Context, req *pb.Net_Game_Entry_LoginReq) (*pb.Net_Game_Entry_LoginRet, error) {

	return &pb.Net_Game_Entry_LoginRet{}, nil
}

// 购买物品
func (t *RankHandle) BuyItem(ctx context.Context, req *pb.Net_Game_Entry_LoginReq) (*pb.Net_Game_Entry_LoginRet, error) {

	return &pb.Net_Game_Entry_LoginRet{}, nil
}
