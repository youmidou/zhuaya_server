有米豆 golang 米豆集群引擎架构
===============
RiceBean 是golang cs集群服务器引擎架构
added by yh @ 2025/5/18 17:08
technical support yh 408309839@qq.com

go get github.com/emirpasic/gods/v2@latest

RiceBean 是一个基于 Pitaya 框架重构的 Golang CS 集群服务器引擎，采用微服务架构设计，支持多种部署方式。
�� 核心服务器组件
GameServer (游戏服务器)
端口：1250 (TCP), 1251 (WebSocket)
功能：处理游戏逻辑、用户管理、房间系统、商店、排行榜等
模块：用户管理、数据访问、游戏入口、邮件、活动、商店、房间等
LoginServer (登录服务器)
功能：用户认证、负载均衡、游戏服务器选择
模块：登录管理、游戏负载均衡、Web服务等
AdminServer (管理服务器)
功能：后台管理、充值管理、配置管理
模块：管理员认证、充值管理、Web管理界面等

�� 项目结构

ricebean/
├── pkg/                    # 核心框架代码
├── examples/               # 示例服务器实现
│   ├── GameServer/        # 游戏服务器
│   ├── LoginServer/       # 登录服务器
│   └── AdminServer/       # 管理服务器
├── framework/             # 基础框架工具
├── ricebean_stack/        # Docker 部署配置
├── ricebran_k8s/         # Kubernetes 部署配置
└── z_tools/              # 工具和协议生成

�� 核心特性
模块化设计: 每个功能都是独立模块，便于维护和扩展
数据访问层: 统一管理 MySQL、Redis、MongoDB
负载均衡: 支持游戏服务器负载均衡
协议支持: TCP、WebSocket、HTTP 多协议支持
集群架构: 基于 NATS + etcd 的分布式架构
限流保护: 内置连接限流和攻击防护
会话管理: 完整的用户会话和断线重连机制

🚀 部署方式
Docker Compose: 用于开发和测试环境
Kubernetes: 用于生产环境部署
支持环境变量: 通过 SERVER_TYPE 控制服务器类型
�� 设计亮点
开箱即用: 提供完整的游戏服务器解决方案
AI友好: 架构设计便于AI生成业务逻辑
灵活组装: 支持单进程或多进程部署
全球服支持: 可扩展为全球分布式架构
协议灵活: 支持多种客户端协议对接
这个工程展现了一个成熟的企业级游戏服务器架构，具有很好的可扩展性和维护性

RiceBean集群架构设计文档
1:集群架构采用nats etcd 在pitaya架构基础重构 完善集群架构和干掉不好的设计 使其拎包即用 补齐所有公共 让只剩下需求逻辑 便于ai写逻辑
2:为每一个进程添加统一模块数据库访问模集中管理mysql rides mongodb 实现任意项目开箱即用
3:将融入gin 实现 应对 各种 http 或者 tcp 或者 http,tcp 的重型服务器 任意组装 游戏服务负载均衡
4:重构扩展协议消息解析接口 让其能对接任意客户端
5:对每一个节点svc服务器的负载均衡
6:考虑有时候客户端用tcp,ws,kcp 只需要像换钻头一样秒换 也能同时支持一组
7:服务器与服务器之间通信用rpc
8:考虑充分利用物理机 一个server进程 负载均衡多个svc服务
9:考虑被攻击监听监听限流技术
10:svc服务熔断技术
11:路由采用 server.service.handler 考虑客户端是pb int32 采用msgId绑定路由地址
12:灵活组装 让svc可以单进程或者多进程 任意组装 不改svc业务逻辑 应对单进程cs集群 多进程cs集群架构 和全球服架构 的任意切换
13:杀掉进程的模块退出处理机制;
docker部署 k8s部署

//代理是Http登录 返回UserId的token 和负载均衡 需要链接网关的GameServer 地址
ProxyServer={
    //Proxy服务器所有公共接口 一个文件一个模块
    proxy_include={},
    proxy_modules={
        //proxy数据访问模块
        proxy_dataaccess={}
        //proxy_game的负载均衡模块
        proxy_game={}
        //代理登录模块
        proxy_login={}
    },
    proxy_svc={},

    1:http请求登录返回={
        Req,//0:成功;1:登录失败;2:限制请求;
        token={ 
            UserId,
            GameId,//
            GameAddress,//链接的游戏服务器地址
            }
        }，
        GameGatewayAddress='127.0.0.1:1249',
    }
    2:获取所有GameServer列表
}
//游戏服务器
GameServer={
    //游戏服务器所有公共接口 一个文件一个模块
    game_include={
        sys_dataaccess //game数据访问接口
        sys_login //登录模块接口
        sys_user//user模块接口
    }
    //游戏所有模块
    game_modules={
        //game数据访问模块
        sys_dataaccess={
            dbtable={} //游戏服的所有访问数据库表结构
            DataAccessManager //数据访问模块
        }
        //游戏服务登录模块
        sys_login={}
        //商店模块
        sys_shop={}
    }
    //接收客户端消息服务
    game_svc={
        login_handle,//接收登录模块消息服务
        shop_handle,//接收商店模块消息服务
        rank_handle,
    },
}