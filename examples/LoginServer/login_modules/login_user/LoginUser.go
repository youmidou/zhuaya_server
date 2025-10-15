package login_user

import (
	"ricebean/examples/LoginServer/login_modules/login_dataaccess/dbtable"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"time"
)

func NewLoginUser(dbUser *dbtable.DBUser) *LoginUser {
	t := &LoginUser{dbUser: dbUser}
	return t
}

/*
	登录用户

规则:
1:LoginUser->DataLoginUser->DBLoginUser
2:;
3:;
*/
type LoginUser struct {
	dbUser     *dbtable.DBUser
	credential string
}

func (t *LoginUser) InitializeUser() {
	t.dbUser.LastLogin = time.Now()
	t.dbUser.LastLogout = time.Now()

}

func (t *LoginUser) GetDataUser() *dbtable.DBUser {
	return t.dbUser
}

func (t *LoginUser) GetUserInfo() *pb.Base_Login_User_LoginUserInfo {
	d := &pb.Base_Login_User_LoginUserInfo{}
	d.UserId = t.dbUser.UserId
	d.UserName = t.dbUser.UserName
	d.Platform = t.dbUser.Platform
	d.Credential = t.credential
	return d
}
func (t *LoginUser) SetCredential(credential string) {
	t.credential = credential
}

func (t *LoginUser) GetUserId() string {
	return t.dbUser.UserId
}

func (t *LoginUser) GetUserName() string {
	return t.dbUser.UserName
}

func (t *LoginUser) GetDeviceId() string {
	return t.dbUser.DeviceId
}

func (t *LoginUser) GetAppleId() string {
	return t.dbUser.AppleSubId
}

func (t *LoginUser) GetPlatform() string {
	return t.dbUser.Platform
}

func (t *LoginUser) GetCredential() string {
	return t.credential
}
