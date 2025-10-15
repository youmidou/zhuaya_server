package game_include

import (
	"ricebean/pkg/interfaces"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

/*
	子游戏-->zjh

author:yh 2025.07.12
功能：
1:
2:
3:
4:
*/
type ZJHManager interface {
	interfaces.Module
	CreateRoom(userId string) ZJHRoom
	GetRoomByUserId(userId string) ZJHRoom
	GetRoomByRoomId(roomId int32) ZJHRoom
}

/*
房间信息
*/
type ZJHRoom interface {
	GetRoomId() int32

	GameOver()

	JoinRoom(userId string) error
	LeaveRoom(userId string) error

	GetRoomInfo() *pb.Base_Game_ZJH_RoomInfo
}
