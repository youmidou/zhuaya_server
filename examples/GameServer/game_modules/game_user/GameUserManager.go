package game_user

import (
	"context"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"ricebean/pkg/modules"
	"ricebean/pkg/timer"
	"time"
)

/*
	全局用户管理器

规则:
1:是被所有其它模块引用的;
*/
type GameUserManager interface {
	interfaces.Module

	AddGameUser(user *GameUser) error //添加用户
	GetGameUser(userId string) *GameUser
	KickGameUser(userId string) // 踢人下线
	KickAllGameUser()

	//-------------------------
	GetGameUserNum() int32 //获取用户数量
}

func NewUserManager(app pitaya.Pitaya) GameUserManager {
	return &GameUserManagerImpl{
		app:              app,
		mUserGameList:    make(map[string]*GameUser), //_def.UserID
		mNetUserMap:      make(map[string]*GameUser), //_def.GSNetID
		mNickNameUserMap: make(map[string]*GameUser), //_def.GameName
	}
}

type GameUserManagerImpl struct {
	modules.Base
	app               pitaya.Pitaya
	mUserGameList     map[string]*GameUser //用户Id获得用户
	mNetUserMap       map[string]*GameUser //
	mNickNameUserMap  map[string]*GameUser //GameName获得用户
	timer             *timer.Timer
	dataAccessManager game_dataaccess.DataAccessManager

	//m_global_server _interfaces.LobbySvc
}

func (t *GameUserManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)
	var err error
	ctx := context.Background()
	err = t.app.GroupCreate(ctx, "UserByUserId")
	if err != nil {
		return err
	}

	return nil
}

func (t *GameUserManagerImpl) AfterInit() {

	//15分钟存数Mysql据库
	t.timer = pitaya.NewTimer(time.Second*60*15, func() {
		logger.Log.Info("save all game user data to mysql ...")
		t.SaveAllGameUser()
	})

}

// 保存所有用户到数据库
func (t *GameUserManagerImpl) SaveAllGameUser() {
	l := len(t.mUserGameList)
	if l == 0 {
		return
	}
	for _, v := range t.mUserGameList {
		user := v.GetDataGameUser()
		t.dataAccessManager.SaveGameUser(user, true)
	}
}

// 添加用户
func (t *GameUserManagerImpl) AddGameUser(user *GameUser) error {
	userId := user.GetUserId()
	nickName := user.GetNickName()

	t.mUserGameList[userId] = user
	t.mNetUserMap[userId] = user
	t.mNickNameUserMap[nickName] = user
	return nil
}

// 踢出用户
func (t *GameUserManagerImpl) KickGameUser(userId string) {
	user := t.GetGameUser(userId)
	if user == nil {
		return
	}
	//----保存用户---------------
	DBGameUser := user.GetDataGameUser()
	t.dataAccessManager.SaveGameUser(DBGameUser, true)
	//----删除用户----------------------
	delete(t.mUserGameList, userId)
	delete(t.mNetUserMap, userId)
	delete(t.mNickNameUserMap, userId)

}

// 提出所有游戏用户
func (t *GameUserManagerImpl) KickAllGameUser() {
	for userId, _ := range t.mUserGameList {
		t.KickGameUser(userId)
	}
}

func (t *GameUserManagerImpl) GetGameUser(userId string) *GameUser {
	return t.mUserGameList[userId]
}

// 在线人数
func (t *GameUserManagerImpl) GetGameUserNum() int32 {
	return int32(len(t.mUserGameList))
}
