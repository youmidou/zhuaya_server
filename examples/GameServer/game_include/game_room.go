package game_include

import (
	"ricebean/pkg/interfaces"
)

type RoomManager interface {
	interfaces.Module

	//EnterRoom(ctx context.Context) (*pb.Net_Room_EnterRoomRet, error)
}
