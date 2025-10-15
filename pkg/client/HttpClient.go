package client

import (
	"ricebean/pkg/serialize/protobuf"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

func NewHttpClient(s string) *HttpClient {
	t := &HttpClient{}
	return t
}

type HttpClient struct {
	Serializer *protobuf.Serializer
}

func (c HttpClient) Send(route string, req *pb.Net_Login_Auth_LoginReq, ret *pb.Net_Login_Auth_LoginRet) {

}
