package game_include

import "ricebean/pkg/interfaces"

/*
	子游戏-->俱乐部

author:yh 2025.07.12
功能：
1:
2:
3:
4:
*/
type ClubManager interface {
	interfaces.Module
	CreateClubRoom() error
	GetClubRoomInfo() error
}
