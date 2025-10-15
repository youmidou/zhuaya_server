package game_entry

import (
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/GameServer/game_modules/game_user"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

/*
	游戏登录入口管理器 Entry

author:yh 2025.07.12
规则：
1:客户端传过来uuid进行账号登录 查询没有就创建 uuid:可以是客户端的唯一标识设备id
1:定时收集打印在线人数
2:注册用户
3:踢人
4:充值
*/
func NewGameEntryManager(app pitaya.Pitaya) game_include.GameEntryManager {
	return &GameEntryManagerImpl{app: app}
}

type GameEntryManagerImpl struct {
	modules.Base
	app               pitaya.Pitaya
	dataAccessManager game_dataaccess.DataAccessManager
	UserManager       game_user.GameUserManager
}

func (t *GameEntryManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)
	t.UserManager = t.app.GetModule(_def.GameUserManager).(game_user.GameUserManager)

	return nil
}
func (t *GameEntryManagerImpl) GetGameUserByUserId(userId string) (*game_user.GameUser, error) {
	//TODO implement me
	dbGameUser, err := t.dataAccessManager.GetDataGameUserByUserId(userId)
	if err != nil {
		return nil, err
	}
	user := game_user.NewGameUser(dbGameUser)
	return user, nil
}

// uuid 创建新用户:这里暂时用设备Id做
func (t *GameEntryManagerImpl) CreateNewGameUser(uuid string) (*game_user.GameUser, error) {

	dbUser, err := t.dataAccessManager.CreateDataGameUser(uuid)
	if err != nil {
		return nil, err
	}
	user := game_user.NewGameUser(dbUser)
	user.IsNewUser = 1

	return user, nil
}
