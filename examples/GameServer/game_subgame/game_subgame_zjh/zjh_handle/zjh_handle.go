package zjh_handle

import (
	"context"
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

type ZJHHandle interface {
	component.Component
	CreateRoom(ctx context.Context, req *pb.Net_Game_ZJH_CreateRoomReq) (*pb.Net_Game_ZJH_CreateRoomRet, error)
	GetRoomInfo(ctx context.Context, req *pb.Net_Game_ZJH_GetSceneRoomInfoReq) (*pb.Net_Game_ZJH_GetSceneRoomInfoRet, error)
	KanPai(ctx context.Context, req *pb.Net_Game_ZJH_KanPaiReq) (*pb.Net_Game_ZJH_KanPaiRet, error)
	BiPai(ctx context.Context, req *pb.Net_Game_ZJH_BiPaiReq) (*pb.Net_Game_ZJH_BiPaiRet, error)
	JiaZhu(ctx context.Context, req *pb.Net_Game_ZJH_JiaZhuReq) (*pb.Net_Game_ZJH_JiaZhuRet, error)
	GenZhu(ctx context.Context, req *pb.Net_Game_ZJH_GenZhuReq) (*pb.Net_Game_ZJH_GenZhuRet, error)
}

type ZJHHandleImpl struct {
	component.Base
	app        pitaya.Pitaya
	ZJHManager game_include.ZJHManager
}

func NewZJHHandle(app pitaya.Pitaya) *ZJHHandleImpl {
	t := &ZJHHandleImpl{app: app}
	return t

}
func (t *ZJHHandleImpl) Init() {
	t.ZJHManager = t.app.GetModule(_def.ZJHManager).(game_include.ZJHManager)
}

// 创建房间
func (t *ZJHHandleImpl) CreateRoom(ctx context.Context, req *pb.Net_Game_ZJH_CreateRoomReq) (*pb.Net_Game_ZJH_CreateRoomRet, error) {
	ret := &pb.Net_Game_ZJH_CreateRoomRet{}
	s := t.app.GetSessionFromCtx(ctx)
	userId := s.UID()

	room := t.ZJHManager.GetRoomByUserId(userId)
	if room != nil {
		ret.Ret = 1
		ret.RoomId = room.GetRoomId()
		return ret, nil
	}
	room = t.ZJHManager.CreateRoom(userId)
	ret.RoomId = room.GetRoomId()

	return ret, nil
}
func (t *ZJHHandleImpl) GetRoomInfo(ctx context.Context, req *pb.Net_Game_ZJH_GetSceneRoomInfoReq) (*pb.Net_Game_ZJH_GetSceneRoomInfoRet, error) {

	return &pb.Net_Game_ZJH_GetSceneRoomInfoRet{}, nil
}

// 看牌
func (t *ZJHHandleImpl) KanPai(ctx context.Context, req *pb.Net_Game_ZJH_KanPaiReq) (*pb.Net_Game_ZJH_KanPaiRet, error) {

	return &pb.Net_Game_ZJH_KanPaiRet{}, nil
}

// 比牌
func (t *ZJHHandleImpl) BiPai(ctx context.Context, req *pb.Net_Game_ZJH_BiPaiReq) (*pb.Net_Game_ZJH_BiPaiRet, error) {

	return &pb.Net_Game_ZJH_BiPaiRet{}, nil
}

// 加注
func (t *ZJHHandleImpl) JiaZhu(ctx context.Context, req *pb.Net_Game_ZJH_JiaZhuReq) (*pb.Net_Game_ZJH_JiaZhuRet, error) {

	return &pb.Net_Game_ZJH_JiaZhuRet{}, nil
}

// 跟注
func (t *ZJHHandleImpl) GenZhu(ctx context.Context, req *pb.Net_Game_ZJH_GenZhuReq) (*pb.Net_Game_ZJH_GenZhuRet, error) {

	return &pb.Net_Game_ZJH_GenZhuRet{}, nil
}

/*
func (t *ZJHHandleImpl) NextOperator(ctx context.Context, req *pb.Net_Game_ZJH_NextOperatorReq) (*pb.Net_Game_ZJH_NextOperatorRet, error) {

		return &pb.Net_Game_ZJH_BettingRet{}, nil
	}
*/
func (t *ZJHHandleImpl) Shutdown() {

}
