package game_user

import (
	"context"
	"errors"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	pitaya "ricebean/pkg"
	"ricebean/pkg/session"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"time"
)

/*
type Impl interface {
}*/

/*
	GameUser 游戏服务用户Impl

规则:
1:是game_models 是数据模型--供--modules(模块引用)
1:GameUser->DataGameUser->DBGameUser
1:被其它模块引用,自身只做数据模型存储不做逻辑操作，不引用其他模块，独立数据模块;
2:dbUser:用户表;
3:dbInbox:收件箱表;
*/
type GameUser struct {
	ctx          context.Context
	dataGameUser *dbtable.DataGameUser //游戏用户数据
	//dbRole       *dbtable.DBRole       //角色表
	//dbInbox      *dbtable.DBInbox      //收件箱表
	//会话器
	session     session.Session
	UserManager *GameUserManagerImpl

	IsNewUser  int32     // true:新用户;false:老用户
	IsOnline   bool      //登录状态true:在线;false:离线;
	updateTime time.Time //更新时间
	app        pitaya.Pitaya
}

// platName _def.PlatName, userId _def.UserID, gameName _def.GameName, netId _def.GSNetID,
// UserManager *GameUserManagerImpl,

func NewGameUser(dataGameUser *dbtable.DataGameUser) *GameUser {
	t := &GameUser{}
	t.dataGameUser = dataGameUser
	t.IsOnline = true
	t.updateTime = time.Now()

	//logger := pitaya.GetDefaultLoggerFromCtx(ctx)
	return t
}

// 加载用户其它数据
func (t *GameUser) LoadingUserData(u *dbtable.DataGameUser) {
	//t.dbRole = u.DBRole
	//t.dbInbox = u.DBInbox
	//初始化inbox
	//t.UserInbox = NewUserInbox()
}

// 初始化用户
func (t *GameUser) InitializeUser() {

	//t.AddCoins(5000000)
}

// 用户Id
func (t *GameUser) GetUserId() string {
	return t.dataGameUser.UserId
}
func (t *GameUser) GetSessionId() string {
	return t.dataGameUser.UserId
}
func (t *GameUser) BindSession() {

}

/*
func (t *GameUser) GetDeviceId() string {
	return t.dbUser.DeviceId
}
func (t *GameUser) GetFacebookId() string {
	return t.dbUser.FacebookId
}

func (t *GameUser) GetAppleSubId() string {
	return t.dbUser.AppleSubId
}
*/
// -----------------------------------------------------
// 用户名称
func (t *GameUser) GetNickName() string {
	return t.dataGameUser.DBRole.NickName
}

// 用户等级
func (t *GameUser) GetLevel() int32 {
	return t.dataGameUser.DBRole.Level
}
func (t *GameUser) GetSceneID() int32 {
	return t.dataGameUser.DBRole.SceneId
}

func (t *GameUser) SetSceneId(sceneId int32) {
	t.dataGameUser.DBRole.SceneId = sceneId
}

func (t *GameUser) SendUser() {

}

// 添加钻石
func (t *GameUser) AddGems(delta int64) bool {
	//给用户加减金币，返回是否操作成功 tempCoins
	if t.dataGameUser.DBRole.Gems+delta < 0 {
		return false
	} else {
		t.dataGameUser.DBRole.Gems += int64(delta)
		return true
	}
}

// 添加金币
func (t *GameUser) AddCoins(delta int64) bool {
	//给用户加减金币，返回是否操作成功 tempCoins
	if t.dataGameUser.DBRole.Coins+delta < 0 {
		return false
	} else {
		t.dataGameUser.DBRole.Coins += int64(delta)
		return true
	}
}

// 获取用户信息
func (t *GameUser) GetUserInfo() *pb.Base_Game_User_GameUserInfo {
	data := &pb.Base_Game_User_GameUserInfo{}
	data.UserId = t.GetUserId()
	//data.NickName = t.GetNickName()
	//data.Level = t.GetLevel()

	return data
}

// 获取数据游戏用户
func (t *GameUser) GetDataGameUser() *dbtable.DataGameUser {
	return t.dataGameUser
}
func (t *GameUser) SetBindContext(app pitaya.Pitaya, ctx context.Context) {
	t.app = app
	t.ctx = ctx
}

// 发送客户端
func (t *GameUser) SendMsg(msgId int32, v interface{}) error {
	//s := t.app.GetSessionFromCtx(t.ctx)
	s := pitaya.GetSessionFromCtx(t.ctx)
	if s == nil {
		return errors.New("session is nil")
	}

	err := s.ResponseMID(t.ctx, uint(msgId), v)
	if err != nil {

	}
	return nil
}

// 推送内部服务器
func (t *GameUser) Push(route string, v interface{}) error {
	s := t.app.GetSessionFromCtx(t.ctx)
	if s == nil {
		return errors.New("session is nil")
	}
	err := s.Push(route, v)
	return err
}
func (t *GameUser) RemoteAddr() string {
	s := pitaya.GetSessionFromCtx(t.ctx)
	return s.RemoteAddr().String()
}
func (t *GameUser) Destroy() {

}

func (t *GameUser) CheckMultipleDevices() {

}
