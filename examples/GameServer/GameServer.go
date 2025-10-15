package main

import (
	"flag"
	"fmt"
	"os"
	"ricebean/examples/GameServer/game_modules/game_activity"
	"ricebean/examples/GameServer/game_modules/game_admin"
	"ricebean/examples/GameServer/game_modules/game_config"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/GameServer/game_modules/game_entry"
	"ricebean/examples/GameServer/game_modules/game_mail"
	"ricebean/examples/GameServer/game_modules/game_rank"
	"ricebean/examples/GameServer/game_modules/game_room"
	"ricebean/examples/GameServer/game_modules/game_shop"
	"ricebean/examples/GameServer/game_modules/game_user"
	"ricebean/examples/GameServer/game_subgame/game_subgame_zjh"
	"ricebean/examples/GameServer/game_subgame/game_subgame_zjh/zjh_handle"
	"ricebean/examples/GameServer/game_svc"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/acceptor"
	"ricebean/pkg/agent"
	"ricebean/pkg/component"
	"ricebean/pkg/config"
	"ricebean/pkg/conn/codec"
	"ricebean/pkg/conn/message"
	"ricebean/pkg/logger"
	"ricebean/pkg/logger/interfaces"
	logruswrapper "ricebean/pkg/logger/logrus"
	"ricebean/pkg/serialize/protobuf"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"ricebean/z_tools/ProtoToCS/Protocal/pb_admin"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/rifflock/lfshook"
	"github.com/sirupsen/logrus"
)

var app pitaya.Pitaya

func main() {
	flag.Parse()
	// 从环境变量获取服务器类型
	serverTypeStr := os.Getenv("SERVER_TYPE")
	// 判断服务器类型
	var serverTypeInt int
	fmt.Printf("环境变量SERVER_TYPE=%s\n", serverTypeStr)
	if serverTypeStr == "1" {
		fmt.Println("启动-测试服务器...")
		serverTypeInt = 1
	} else if serverTypeStr == "2" {
		fmt.Println("启动-正式服务器...")
		serverTypeInt = 2
	} else {
		fmt.Println("启动-编辑器模式...")
		serverTypeInt = 0
	}
	if serverTypeInt == 0 {
	}

	logger.SetLogger(gameLogger())
	svType := flag.String("type", _def.GameServer, "the server type")
	serverMetadata := map[string]string{
		"ipaddress": "192.168.1.100:1250", // Replace with actual public IP
	}
	cfg := config.NewDefaultPitayaConfig()
	//默认构建器
	builder := pitaya.NewDefaultBuilder(true, *svType, pitaya.Cluster, serverMetadata, *cfg)
	//----考虑-----------
	//有米豆golang 米豆集群引擎架构
	//--------------网关模块--------------------------------
	builder.Serializer = protobuf.NewSerializer() // 设置 Protobuf 序列化器
	//数据包编解码器
	builder.PacketCodec = codec.NewYmdPacket()
	//消息->编码器
	builder.MessageCodec = message.NewYmdMessageCodec(cfg.Handler.Messages.Compression)
	//----RPC内部解码包---------------
	//builder.PacketCodecRpc = packet_codec.NewYmdPacket()
	//builder.MessageCodecRpc = message.NewYmdMessageCodec()

	tcp := acceptor.NewTCPAcceptor(fmt.Sprintf(":%d", 1250))
	builder.AddAcceptor(tcp)
	tcp2 := acceptor.NewWSAcceptor(fmt.Sprintf(":%d", 1251))
	builder.AddAcceptor(tcp2)
	//-------------------消息限速tcp列子----------------------------------------
	/*
			vConfig := viper.New()
			vConfig.Set("pitaya.conn.ratelimiting.limit", 5)
			vConfig.Set("pitaya.conn.ratelimiting.interval", time.Minute)
			pConfig := config.NewConfig(vConfig)
			rateLimitConfig := config.NewPitayaConfig(pConfig).Conn.RateLimiting
			tcp2 := acceptorwrapper.WithWrappers(
				acceptor.NewTCPAcceptor(fmt.Sprintf(":%d", 1249)),
				acceptorwrapper.NewRateLimitingWrapper(builder.MetricsReporters, rateLimitConfig))
			builder.AddAcceptor(tcp2)
		//---------------------------------------------------------
	*/
	app = builder.Build()
	defer app.Shutdown()
	//---------网关路由拦截验证-------------------------------
	gatewayVerify := game_entry.NewGatewayVerify(app)
	//:设计规则 拦截验证每一条消息 要想发其他消息必须是登录成功状态否则拦截
	builder.IsLoginVerification(func(a agent.Agent, msg *message.Message) bool {
		switch int32(msg.MsgId) {
		case int32(pb.Cmd_Game_Entry_Login), int32(pb.Cmd_Game_Entry_Reconnect), int32(pb.Cmd_Game_Entry_KeepAlive):
		default:
			defer a.Close()
		}
		return true
	})
	//首次握手验证不过断开 发送其它消息 验证 uuid
	//builder.SessionPool.AddHandshakeValidator("loginValidator", gatewayVerify.FirstLoginValidator)
	//拦截验证每一条消息
	builder.HandlerHooks.BeforeHandler.PushBack(gatewayVerify.LocalMessageValidatorBefore)
	builder.HandlerHooks.AfterHandler.PushBack(gatewayVerify.LocalMessageValidatorAfter)
	builder.RemoteHooks.BeforeHandler.PushBack(gatewayVerify.RemoteMessageValidatorBefore)
	builder.RemoteHooks.AfterHandler.PushBack(gatewayVerify.RemoteMessageValidatorAfter)
	//YmdConfigBase。ymd_config
	//--------------初始化游戏配置模块--------------------------------
	err := app.RegisterModule(game_config.NewConfigManager(app), _def.ConfigManager)
	if err != nil {
		return
	}
	//--------------初始化数据访问模块--------------------------------
	err = app.RegisterModule(game_dataaccess.NewDataAccessManager(app), _def.DataAccessManager)
	if err != nil {
		return
	}
	//--------------初始化User模块--------------------------------
	err = app.RegisterModule(game_user.NewUserManager(app), _def.GameUserManager)
	if err != nil {
		return
	}
	//app.GetModule("MysqlModule").(sys_modules.DataAccessManager).Open()
	//-----------功能模块--------------------------
	//----游戏入口管理器---
	err = app.RegisterModule(game_entry.NewGameEntryManager(app), _def.GameEntryManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_mail.NewMailManager(app), _def.MailManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_rank.NewRankManager(app), _def.RankManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_activity.NewActivityManager(app), _def.ActivityManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_shop.NewShopManager(app), _def.ShopManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_room.NewRoomManager(app), _def.RoomManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_subgame_zjh.NewZJHManager(app), _def.ZJHManager)
	if err != nil {
		return
	}

	err = app.RegisterModule(game_admin.NewAdminManager(app), _def.AdminManager)
	if err != nil {
		return
	}

	//-----------消息-接收服务模块处理------游戏服务-----------------
	app.Register(game_svc.NewGameEntryHandle(app), component.WithName(_def.GameEntrySvc))
	app.Register(game_svc.NewShopHandle(app), component.WithName(_def.ShopSvc))
	app.Register(game_svc.NewActivityHandle(app), component.WithName(_def.ActivitySvc))
	app.Register(game_svc.NewRankHandle(app), component.WithName(_def.RankSvc))
	app.Register(game_svc.NewAdminHandle(app), component.WithName(_def.AdminSvc))
	app.Register(zjh_handle.NewZJHHandle(app), component.WithName(_def.RoomSvc))

	//app.RegisterRemote(game_svc.NewRoomHandle(app), component.WithName(_def.RoomSvc))

	//app.Register(lobby_svc.NewMailHandle(app), component.WithName("mail"))
	//serverType.remoteName.methodName
	//接收路由地址 server.service.handler 路由地址--绑定-->客户端int32协议
	err = app.SetDictionary(map[string]uint32{
		"Game.Entry.Login":     uint32(pb.Cmd_Game_Entry_Login),     //登录授权
		"Game.Entry.Logout":    uint32(pb.Cmd_Game_Entry_Logout),    //登出
		"Game.Entry.KeepAlive": uint32(pb.Cmd_Game_Entry_KeepAlive), //心跳包
		"Game.Entry.Reconnect": uint32(pb.Cmd_Game_Entry_Reconnect), //断线重新连接

		"Game.Shop.GetShopInfo": uint32(pb.Cmd_Game_Shop_GetShopInfo), //商店信息
		"Game.Shop.BuyItem":     uint32(pb.Cmd_Game_Shop_BuyItem),     //购买商品
		"Game.Shop.Pay":         uint32(pb.Cmd_Game_Shop_Pay),         //支付
		//-----房间消息-------
		//"Room.Room.EnterRoom":   uint32(pb.Cmd_Room_EnterRoom),   //进入房间
		//"Room.Room.LeaveRoom":   uint32(pb.Cmd_Room_LeaveRoom),   //离开房间
		//"Room.Room.GetRoomInfo": uint32(pb.Cmd_Room_GetRoomInfo), //获取房间信息

		"Admin.Game.UserAddCurrency": uint32(pb_admin.Cmd_Admin_UserAddCurrency), //获取房间信息

	})

	if err != nil {
		fmt.Printf("error setting route dictionary %s\n", err.Error())
	}

	app.Start()

}

func gameLogger() interfaces.Logger {
	plog := logrus.New()
	plog.Formatter = new(logrus.TextFormatter)
	plog.Level = logrus.DebugLevel

	log := plog.WithFields(logrus.Fields{
		"source": "ricebean", //pitaya
	})

	//------------------------------------
	// 配置日志切割规则：每天生成一个文件，保留 7 天
	logPath := "./logs/app.log" // 日志文件路径
	writer, _ := rotatelogs.New(
		logPath+".%Y%m%d",                         // 切割后的文件名格式（如 app.log.20240520）
		rotatelogs.WithMaxAge(7*24*time.Hour),     // 日志保留 7 天
		rotatelogs.WithRotationTime(24*time.Hour), // 每 24 小时切割一次
	)

	// 给 logger 设置日志切割 Hook
	plog.AddHook(lfshook.NewHook(
		lfshook.WriterMap{
			logrus.InfoLevel:  writer, // Info 及以上级别日志写入切割文件
			logrus.WarnLevel:  writer,
			logrus.ErrorLevel: writer,
			logrus.FatalLevel: writer,
			logrus.PanicLevel: writer,
		},
		&logrus.TextFormatter{ // 日志格式
			TimestampFormat: "2006-01-02 15:04:05.000",
		},
	))
	//------------------------------------
	return logruswrapper.NewWithFieldLogger(log)
}
