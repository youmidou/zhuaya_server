package login_include

import (
	"ricebean/pkg/interfaces"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

type LoginEntryManager interface {
	interfaces.Module

	//----------------------------------------------------------------

	Login(req *pb.Net_Login_Entry_LoginReq) (*pb.Net_Login_Entry_LoginRet, error)
	Logout(req *pb.Net_Login_Entry_LogoutReq) (*pb.Net_Login_Entry_LogoutRet, error)
	Register(req *pb.Net_Login_Entry_RegisterReq) (*pb.Net_Login_Entry_RegisterRet, error)
}
