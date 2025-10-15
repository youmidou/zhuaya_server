package main

import (
	"flag"
	"fmt"
	"ricebean/examples/LoginServer/login_modules/login_dataaccess"
	"ricebean/examples/LoginServer/login_modules/login_entry"
	"ricebean/examples/LoginServer/login_modules/login_game"
	"ricebean/examples/LoginServer/login_modules/login_user"
	"ricebean/examples/LoginServer/login_modules/login_web"
	"ricebean/examples/LoginServer/login_svc"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/config"
	"ricebean/pkg/conn/codec"
	"ricebean/pkg/conn/message"
	"ricebean/pkg/serialize/protobuf"
)

var app pitaya.Pitaya

func main() {
	//负载均衡代理服务器

	svType := flag.String("type", _def.LoginServer, "the server type")
	serverMetadata := map[string]string{
		"ipaddress": "192.168.1.100:1250", // Replace with actual public IP
	}
	cfg := config.NewDefaultPitayaConfig()

	builder := pitaya.NewDefaultBuilder(false, *svType, pitaya.Cluster, serverMetadata, *cfg)
	//数据包编解码器
	builder.PacketCodec = codec.NewYmdPacket()
	//消息->编码器
	builder.MessageCodec = message.NewYmdMessageCodec(cfg.Handler.Messages.Compression)
	builder.Serializer = protobuf.NewSerializer() // 设置 Protobuf 序列化器

	app = builder.Build()
	defer app.Shutdown()

	//--------------初始化数据访问模块--------------------------------
	err := app.RegisterModule(login_dataaccess.NewDataAccessManager(app), _def.LoginDataAccessManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(login_user.NewLoginUserManager(app), _def.LoginUserManager)
	if err != nil {
		return
	}
	//----游戏服务器负载均衡模块--------------------------------------
	err = app.RegisterModule(login_game.NewGameLoadBalancingManager(app), _def.LoginGameLoadBalancingManager)
	if err != nil {
		return
	}
	//----登录入口模块----------------------------------------------
	err = app.RegisterModule(login_entry.NewLoginEntryManager(app), _def.LoginEntryManager)
	if err != nil {
		return
	}

	//--------web服务处理器------------------------------------------
	err = app.RegisterModule(login_web.NewLoginWebManager(app), _def.LoginWebManager)
	if err != nil {
		return
	}

	//----消息处理服务------------------------------
	loginHandle := login_svc.NewLoginHandle(app)
	app.Register(loginHandle, component.WithName(_def.LoginHandle))

	//接收路由地址 server.service.handler Game.LobbySvc.1001002 not found
	err = app.SetDictionary(map[string]uint32{
		//"Login.Login": uint32(pb.Cmd_Login_Login), //登录
	})
	if err != nil {
		fmt.Printf("error setting route dictionary %s\n", err.Error())
	}

	app.Start()

	//--------启动web服务处理器-----------------------------------------------------

}
