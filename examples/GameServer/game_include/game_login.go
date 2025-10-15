package game_include

import (
	"ricebean/examples/GameServer/game_modules/game_user"
	"ricebean/pkg/interfaces"
)

/*
	大厅登录模块管理器

author:yh 2025.07.12
功能：
1:定时收集打印在线人数
2:注册用户
3:踢人
4:充值
*/
type GameEntryManager interface {
	interfaces.Module

	GetGameUserByUserId(userId string) (*game_user.GameUser, error) //userId登录
	//LoginByDeviceId(deviceId string) (*game_user.GameUser, error) //设备Id登录
	CreateNewGameUser(uuid string) (*game_user.GameUser, error) //创建用户
	//LoadingUserData(user *game_user.GameUser) error
}
