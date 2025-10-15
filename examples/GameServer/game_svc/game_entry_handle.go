package game_svc

import (
	"context"
	"encoding/json"
	"errors"
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_modules/game_user"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/timer"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"time"
)

type CredentialInfo struct {
	UserId     string `json:"userId"`
	DeviceId   string `json:"deviceId"`
	FacebookId string `json:"facebookId"`
	AppleSubId string `json:"appleSubId"`
}

/*
	游戏入口处理服务器

author:yh 2025.07.12
规则：
1:
2:
3:
4:
*/
type GameEntryHandle struct {
	component.Base
	app              pitaya.Pitaya
	timer            *timer.Timer
	UserManager      game_user.GameUserManager
	GameEntryManager game_include.GameEntryManager

	//roomManager game_include.RoomManager
}

func NewGameEntryHandle(app pitaya.Pitaya) *GameEntryHandle {
	t := &GameEntryHandle{app: app}
	return t

}
func (t *GameEntryHandle) Init() {

	t.GameEntryManager = t.app.GetModule(_def.GameEntryManager).(game_include.GameEntryManager)
	t.UserManager = t.app.GetModule(_def.GameUserManager).(game_user.GameUserManager)
	//t.roomManager = t.app.GetModule(_def.RoomManager).(game_include.RoomManager)

}
func (t *GameEntryHandle) AfterInit() {
	/*
		if t.timer != nil {
		}
		t.timer.Stop()
		t.timer = pitaya.NewTimer(time.Second*3, func() {
			count2 := t.app.GetNumberOfConnectedClients()
			println("发送房间链接=>", count2)
			ctx := context.Background()
			enterRoom, ok := t.InternalComm.GetRoom().EnterRoom(ctx)
			if ok != nil {

			}
			if enterRoom != nil {

			}
		})
	*/
}

//-------------------------------------------

func (t *GameEntryHandle) Login(ctx context.Context, req *pb.Net_Game_Entry_LoginReq) (*pb.Net_Game_Entry_LoginRet, error) {
	ret := &pb.Net_Game_Entry_LoginRet{}
	//#region ======TODO login逻辑===================================================
	//---userId登录-----LoginToken
	loginToken, err := t.getDataByCredential(req.Credential)
	if err != nil {
		ret.Ret = 1 //凭据错误
		return ret, nil
	}
	//userId := uuid.New().String()
	userId := loginToken.UserId

	var user *game_user.GameUser = nil
	//检查是否已经登录----------
	user = t.UserManager.GetGameUser(userId)
	if user != nil {
		//检查是否有多设备登录
		user.CheckMultipleDevices()
	} else {
		//设备Id登录 userId 查询用户
		user, _ = t.GameEntryManager.GetGameUserByUserId(userId)
		//创建用户
		if user == nil {
			user, err = t.GameEntryManager.CreateNewGameUser(userId)
			if err != nil || user == nil {
				return nil, errors.New("create gameUser fail")
			}
		}
	}

	user.SetBindContext(t.app, ctx)
	//----初始化user------
	user.InitializeUser()
	//#endregion ====================================================================

	err = t.UserManager.AddGameUser(user)
	if err != nil {
		return nil, errors.New("add user fail")
	}
	//-------------------------------------------------

	ret.ServerTime = time.Now().Unix() //服务器时间
	ret.Credential = ""                //登录凭证

	return ret, nil
}

// 心跳
func (t *GameEntryHandle) KeepAlive(ctx context.Context, req *pb.Net_Game_Entry_KeepAliveReq) (*pb.Net_Game_Entry_KeepAliveRet, error) {

	return &pb.Net_Game_Entry_KeepAliveRet{}, nil
}

// 断线重连
func (t *GameEntryHandle) Disconnection(ctx context.Context, req *pb.Net_Game_Entry_ReconnectReq) (*pb.Net_Game_Entry_ReconnectRet, error) {

	return &pb.Net_Game_Entry_ReconnectRet{}, nil
}

//--------------------------------------------------

func (t *GameEntryHandle) Logout(ctx context.Context, req *pb.Net_Game_Entry_LogoutReq) (*pb.Net_Game_Entry_LogoutRet, error) {

	return &pb.Net_Game_Entry_LogoutRet{}, nil
}

// ------------------------------------------------
func (t *GameEntryHandle) getDataByCredential(credential string) (*CredentialInfo, error) {
	c := &CredentialInfo{}
	err := json.Unmarshal([]byte(credential), c)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (t *GameEntryHandle) setDataByCredential(userId string, deviceId string, facebookId string, appleSubId string) (string, error) {
	c := &CredentialInfo{}
	c.UserId = userId
	c.DeviceId = deviceId
	c.FacebookId = facebookId
	c.AppleSubId = appleSubId
	credential, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(credential), nil
}

/*

// 用户登出
func (t *GameEntryHandle) Logout(ctx context.Context, req *pb.Net_Game_Entry_LogoutReq) (*pb.Net_Game_Entry_LogoutRet, error) {
	logger := pitaya.GetDefaultLoggerFromCtx(ctx)
	ret := &pb.Net_Game_Entry_LogoutRet{}
	logger.Info("开始绑定UserId....")
	s := t.app.GetSessionFromCtx(ctx)
	s.Bind(ctx, "User11111")
	uid := s.UID()
	if uid != "" {

	}
	/*
		deviceId := req.DeviceId //设备Id
		//rides
		//t.setDataByCredential()
		//#region ======TODO login逻辑===================================================
		var user *game_user.GameUser = nil
		//---userId登录-----
		credentialInfo, err := t.getDataByCredential(req.Credential)
		if credentialInfo != nil && err == nil {
			if credentialInfo.UserId != "" && credentialInfo.DeviceId != "" &&
				req.DeviceId == credentialInfo.DeviceId {
				user, err = t.GameEntryManager.LoginByUserId(credentialInfo.UserId)
				if err != nil {
					logger.Error("<UNK>")
				}
			} else {
				return nil, errors.New("非法用户验证失败")
			}
		}
		//设备Id登录
		if user == nil {
			user, err = t.GameEntryManager.LoginByDeviceId(deviceId)
			if err != nil {
				return nil, errors.New("create user fail")
			}
		}
		//创建用户
		if user == nil {
			userId := uuid.New().String()
			user, err = t.GameEntryManager.CreateNewUser(userId)
			if err != nil {
				return nil, errors.New("create user fail")
			}
		}

		//加载dbUser 下的其它引用表
		err = t.GameEntryManager.LoadingUserData(user)
		if err != nil {
			return nil, errors.New("load user fail")
		}
		//----初始化user------
		user.InitializeUser()
		//#endregion ====================================================================

		// 绑定到Session和缓存到User管理器里
		t.GameEntryManager.SetSessionBindUser(ctx, user)
		// 保存User
		//t.GameEntryManager.SaveUserAll()
		//更新用户的credential
		//credential, _ := t.setDataByCredential(user.GetUserId(), user.GetDeviceId(), user.GetFacebookId(), user.GetAppleSubId())
		//ret.Credential = credential

		err = t.UserManager.AddGameUser(user)
		if err != nil {
			return nil, errors.New("add user fail")
		}
		//logger.Infof("Login UserManager->AddLoginUser:UserId: %s, DeviceId: %s", user.GetUserId(), user.GetDeviceId())
*/
//t.GameEntryManager.LoginResult()
// 添加用户到Session里
//s.SetUser()
/*
		enterRoom, ok := t.roomManager.EnterRoom(ctx) //t.InternalComm.GetRoom().EnterRoom(ctx)
		if ok != nil {
		}
		if enterRoom != nil {
		}
		//t.InternalComm.EnterRoom()
		s.PushToFront(ctx)
		t.UserManager.GetUser("sss")
			err := s.Bind(ctx, "9ss")
			if err != nil {
				logger.Error(fmt.Sprintf("Failed to bind session %s", err))
				return nil, pitaya.Error(err, "RH-000", map[string]string{"failed": "bind"})
			}

			s.Bind(ctx, "999")

	//ctx context.Context, platName _def.PlatName, userId _def.UserID, role_name _def.GameName, netId _def.GSNetID

	//t.UserManager.AddUser(ctx, "platName", "userId")
	//t.UserManager.GetUser(s.UID())
	ret.Ret = 0
	ret.IsFirstLogin = true
	ret.Credential = "sssss"


return ret, nil
}

*/
