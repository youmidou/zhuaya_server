package main

import (
	"flag"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/config"
	"ricebean/pkg/conn/codec"
	"ricebean/pkg/conn/message"
	"ricebean/pkg/serialize/protobuf"
)

/*
	日志收集服务器

规则:
1:所有的GameServer--nats-->LogCollectorServer;然后由LogServer统一存储日志数据
2:这里存储日志搜集 如登录,下线;
3:;
*/
var app pitaya.Pitaya

func main() {

	svType := flag.String("type", _def.LogCollectorServer, "the server type")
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

	app.Start()
}
