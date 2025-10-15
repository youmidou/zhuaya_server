package main

import (
	"flag"
	"fmt"
	"ricebean/examples/AdminServer/admin_handle"
	"ricebean/examples/AdminServer/admin_modules/admin_config"
	"ricebean/examples/AdminServer/admin_modules/admin_dataaccess"
	"ricebean/examples/AdminServer/admin_modules/admin_login"
	"ricebean/examples/AdminServer/admin_modules/admin_recharge"
	"ricebean/examples/AdminServer/admin_modules/admin_web"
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

	svType := flag.String("type", _def.AdminServer, "the server type")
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
	//--------------初始化游戏配置模块--------------------------------
	err := app.RegisterModule(admin_config.NewAdminConfigManager(app), _def.AdminConfigManager)
	if err != nil {
		return
	}
	//--------------初始化数据访问模块--------------------------------
	err = app.RegisterModule(admin_dataaccess.NewDataAccessManager(app), _def.AdminDataAccessManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(admin_login.NewLoginManager(app), _def.AdminGameLoginManager)
	if err != nil {
		return
	}
	//----充值管理器--------------------------------------
	err = app.RegisterModule(admin_recharge.NewAdminRechargeManager(app), _def.AdminRechargeManager)
	if err != nil {
		return
	}

	//----web服务处理器-----------------------------------------------------
	err = app.RegisterModule(admin_web.NewAdminWebManager(app), _def.AdminWebManage)
	if err != nil {
		return
	}

	//----消息处理服务------------------------------
	adminySvc := admin_handle.NewAdminHandle(app)
	app.Register(adminySvc, component.WithName(_def.InternalAdminSvc))

	//接收路由地址 server.service.handler Game.LobbySvc.1001002 not found
	err = app.SetDictionary(map[string]uint32{
		//"Login.Login": uint32(pb.Cmd_Login_Login), //登录
	})
	if err != nil {
		fmt.Printf("error setting route dictionary %s\n", err.Error())
	}

	app.Start()

}
