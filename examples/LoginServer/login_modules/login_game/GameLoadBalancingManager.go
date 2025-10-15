package login_game

import (
	"github.com/pkg/errors"
	"ricebean/examples/LoginServer/login_modules/login_dataaccess"
	"ricebean/examples/LoginServer/login_modules/login_user"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/cluster"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

type GameLoadBalancingManager interface {
	interfaces.Module
	GetLoadBalancingGameInfo(userId string) (*pb.Base_Login_Entry_GameInfo, error)
}

func NewGameLoadBalancingManager(app pitaya.Pitaya) GameLoadBalancingManager {
	t := &GameLoadBalancingManagerImpl{app: app}
	return t
}

/*
	代理-负载均衡-游戏服务器

规则
1:根据userId ；
1:根据userId ；
*/
type GameLoadBalancingManagerImpl struct {
	modules.Base
	app               pitaya.Pitaya
	dataAccessManager login_dataaccess.DataAccessManager
	loginUserManager  login_user.LoginUserManager
}

func (t *GameLoadBalancingManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.LoginDataAccessManager).(login_dataaccess.DataAccessManager)
	t.loginUserManager = t.app.GetModule(_def.LoginUserManager).(login_user.LoginUserManager)

	return nil
}
func (t *GameLoadBalancingManagerImpl) getGameInfo(gameServer *cluster.Server) *pb.Base_Login_Entry_GameInfo {
	gameInfo := &pb.Base_Login_Entry_GameInfo{}
	gameInfo.GameId = gameServer.ID
	gameInfo.GameType = gameServer.Type
	gameInfo.GameAddress = "127.0.0.1:1250"
	return gameInfo
}

// 获取负载均衡的userId->gameId
func (t *GameLoadBalancingManagerImpl) GetLoadBalancingGameInfo(userId string) (*pb.Base_Login_Entry_GameInfo, error) {
	var gameInfo *pb.Base_Login_Entry_GameInfo
	var err error
	var gameServer *cluster.Server
	//数据读取
	gameId := t.dataAccessManager.GetGameIdByUserId(userId)
	//------有效服务器--返回有效服务器GameId信息------
	if gameId != "" {
		gameServer, err = t.app.GetServerByID(gameId)
		if err == nil {
			gameInfo = t.getGameInfo(gameServer)
			return gameInfo, nil
		}
	}
	//获取所有游戏服
	gameServers, _ := t.app.GetServersByType(_def.GameServer)
	if len(gameServers) == 0 {
		return nil, errors.New("No game servers available") //没有可用的游戏服务器
	}
	//----没有就分配一个游戏服务器给用户---
	//----规则 挨着
	for _, game := range gameServers {
		gameInfo = t.getGameInfo(game)
		_ = t.dataAccessManager.SetGameIdByUserId(userId, game.ID)
		return gameInfo, nil
	}
	return nil, nil
}

/*
	将用户负载均衡到指定-->游戏服务器里

规则
1:根据userId ；
1:根据userId ；
*/
func (t *GameLoadBalancingManagerImpl) GetGameListByUserId(userId string) {
	//获取所有游戏服
	gameServers, err := t.app.GetServersByType("Game") //t.app.GetServerByID("Game")
	if err != nil {
		return
	}
	for gId, game := range gameServers {

		if gId == "" && game != nil {

		}
	}

}

/*
	获取游戏服务器列表

规则
1:根据userId ；
1:根据userId ；
*/
func (t *GameLoadBalancingManagerImpl) GetGameList() map[string]*cluster.Server {
	gameServers, err := t.app.GetServersByType("Game") //t.app.GetServerByID("Game")
	if err != nil {
	}
	return gameServers
}

//GameLoadBalancingManagerImpl
