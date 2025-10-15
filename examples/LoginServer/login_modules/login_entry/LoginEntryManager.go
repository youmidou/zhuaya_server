package login_entry

import (
	"ricebean/examples/LoginServer/login_include"
	"ricebean/examples/LoginServer/login_modules/login_dataaccess"
	dbtable "ricebean/examples/LoginServer/login_modules/login_dataaccess/dbtable"
	"ricebean/examples/LoginServer/login_modules/login_game"
	"ricebean/examples/LoginServer/login_modules/login_user"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
	"ricebean/pkg/ymd_credential"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

// CredentialInfo 凭证信息结构 LoginCredential

/*
	登录入口管理器

author:yh 2025.08.21
规则：
1:；
2:；
3:；
*/
func NewLoginEntryManager(app pitaya.Pitaya) login_include.LoginEntryManager {
	t := &LoginEntryManagerImpl{app: app}
	return t
}

type LoginEntryManagerImpl struct {
	modules.Base
	app                      pitaya.Pitaya
	dataAccessManager        login_dataaccess.DataAccessManager
	loginUserManager         login_user.LoginUserManager
	gameLoadBalancingManager login_game.GameLoadBalancingManager
	generateLoginCredential  *ymd_credential.GenerateLoginCredential
}

func (t *LoginEntryManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.LoginDataAccessManager).(login_dataaccess.DataAccessManager)
	t.loginUserManager = t.app.GetModule(_def.LoginUserManager).(login_user.LoginUserManager)
	t.gameLoadBalancingManager = t.app.GetModule(_def.LoginGameLoadBalancingManager).(login_game.GameLoadBalancingManager)
	t.generateLoginCredential = ymd_credential.NewGenerateLoginCredential("ymd")
	return nil
}

// 登录
func (t *LoginEntryManagerImpl) Login(req *pb.Net_Login_Entry_LoginReq) (*pb.Net_Login_Entry_LoginRet, error) {
	ret := &pb.Net_Login_Entry_LoginRet{}
	if len(req.DeviceId) == 0 {
		ret.Ret = 1
		return ret, nil //errors.New("device id is empty")
	}

	var dbUser *dbtable.DBUser = nil
	var err error
	//----------------------------------------------------------------------
	if dbUser == nil && req.FacebookId != "" {
		dbUser, _ = t.dataAccessManager.GetDBUserByFacebookId(req.FacebookId)
	}
	if dbUser == nil && req.AppleId != "" {
		dbUser, _ = t.dataAccessManager.GetDBUserByAppleSubId(req.AppleId)
	}
	if dbUser == nil && req.DeviceId != "" {
		//----设备Id登录---------------------
		dbUser, _ = t.dataAccessManager.GetDBUserByDeviceId(req.DeviceId)
	}
	//----------------------------------------------------------------

	//创建用户
	if dbUser == nil {
		//userId := uuid.New().String()
		dbUser, err = t.dataAccessManager.CreateUser(req.DeviceId)
		if err != nil {
			ret.Ret = 1
			ret.ErrorMessage = "未知错误"
			return ret, nil //errors.New("create user fail")
		}
	}

	user := login_user.NewLoginUser(dbUser)
	//----初始化user------
	user.InitializeUser()

	//-------------------------------
	//----负载均衡分配游戏服务器网关地址----------
	gameInfo, err1 := t.gameLoadBalancingManager.GetLoadBalancingGameInfo(user.GetUserId())
	if err1 != nil {
		ret.Ret = 2
		ret.ErrorMessage = "关服维护中..."
		return ret, nil //errors.New("gameLoadBalancing fail")
	}
	ret.GameServerAddress = gameInfo.GameAddress
	//-------------------------------
	d := &ymd_credential.CredentialInfo{}
	d.UserId = user.GetUserId()
	d.DeviceId = user.GetDeviceId()
	str, _ := t.generateLoginCredential.SetCredentialInfo(d)
	user.SetCredential(str)

	t.loginUserManager.AddLoginUser(user)

	//----保存DataLoginUser
	t.dataAccessManager.SaveDataUser(user.GetDataUser(), true)

	ret.Ret = 0
	ret.LoginUserInfo = user.GetUserInfo()

	return ret, nil
}

// 登出
func (t *LoginEntryManagerImpl) Logout(req *pb.Net_Login_Entry_LogoutReq) (*pb.Net_Login_Entry_LogoutRet, error) {

	return &pb.Net_Login_Entry_LogoutRet{}, nil
}

// 注册
func (t *LoginEntryManagerImpl) Register(req *pb.Net_Login_Entry_RegisterReq) (*pb.Net_Login_Entry_RegisterRet, error) {

	return &pb.Net_Login_Entry_RegisterRet{}, nil
}

func (t *LoginEntryManagerImpl) LoadingUserData(user *login_user.LoginUser) error {

	return nil
}

func (t *LoginEntryManagerImpl) GetCredentialInfo(credential string) *ymd_credential.CredentialInfo {
	c := &ymd_credential.CredentialInfo{}

	return c
}
func (t *LoginEntryManagerImpl) SetCredentialInfo(credential *ymd_credential.CredentialInfo) string {

	return ""
}

/*
// userId登录
func (t *LoginEntryManagerImpl) LoginByUserId(userId string) (*login_user.LoginUser, error) {
	dbUser, err := t.dataAccessManager.GetDBUserByUserId(userId)
	if err != nil {
		return nil, err
	}
	user := login_user.NewUser(dbUser)
	return user, nil
}

// DeviceId登录
func (t *LoginEntryManagerImpl) LoginByDeviceId(deviceId string) (*login_user.LoginUser, error) {
	dbUser, err := t.dataAccessManager.GetDBUserByUserId(deviceId)
	if err != nil {
		return nil, err
	}
	user := login_user.NewUser(dbUser)
	return user, nil
}

// facebook登录
func (t *LoginEntryManagerImpl) LoginByFacebookId(facebookId string) *login_user.LoginUser {

	return &login_user.LoginUser{}
}

// 苹果账号登录
func (t *LoginEntryManagerImpl) LoginByAppleId(appleId string) *login_user.LoginUser {

	return &login_user.LoginUser{}
}
*/
