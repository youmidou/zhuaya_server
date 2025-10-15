package login_web

import (
	"context"
	"fmt"
	"net/http"
	"ricebean/examples/LoginServer/login_include"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"time"

	"github.com/gin-gonic/gin"
)

/*
	代理Web模块管理器

author:yh 2025.07.22
功能：
1:以gin做http服务
2:负载均衡GameServer
3:
4:
*/
type LoginWebManager interface {
	interfaces.Module
}

func NewLoginWebManager(app pitaya.Pitaya) LoginWebManager {
	return &LoginWebManagerImpl{app: app}
}

type LoginWebManagerImpl struct {
	modules.Base
	app pitaya.Pitaya

	r                 *gin.Engine
	loginEntryManager login_include.LoginEntryManager
}

func (t *LoginWebManagerImpl) Init() error {
	t.loginEntryManager = t.app.GetModule(_def.LoginEntryManager).(login_include.LoginEntryManager)
	return nil
}

// 初始化后
func (t *LoginWebManagerImpl) AfterInit() {
	ctx := context.Background()
	logger := pitaya.GetDefaultLoggerFromCtx(ctx)

	serverId := t.app.GetServerID()
	servers := t.app.GetServers()

	game, err := t.app.GetServersByType("Game") //t.app.GetServerByID("Game")
	if err != nil {
	}
	if len(servers) == 0 || game != nil {

	}
	logger.Info("GameId serverId....%s", serverId)

	go t.Start()
}

func (t *LoginWebManagerImpl) Start() {
	t.r = gin.Default()
	// 使用 CORS 中间件
	t.r.Use(t.CORS())

	// 加载模板
	//r.LoadHTMLGlob("templates/*/*.html")
	// 设置静态文件目录
	//r.Static("/static", "./static")
	t.InitializeRouting(t.r)
	// 返回简单的JSON对象

	go func() {
		for {
			if !t.app.IsRunning() {
				time.Sleep(1 * time.Second)
				continue
			}
			t.r.Run(":8888")

		}

	}()

}
func (t *LoginWebManagerImpl) CORS() gin.HandlerFunc {
	return func(context *gin.Context) {
		// 允许 origin 字段中的域发送请求
		context.Writer.Header().Add("Access-Control-Allow-Origin", "*")
		// 设置预验请求有效期为 86400 秒
		context.Writer.Header().Set("Access-Control-Max-Age", "86400")
		// 设置允许请求的方法
		context.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE, PATCH")
		// 设置允许请求的 Header
		context.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Apitoken")
		// 设置拿到除基本字段外的其他字段，如上面的Apitoken
		context.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Headers")
		// 配置是否可以带认证信息
		context.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		// OPTIONS请求返回200
		if context.Request.Method == "OPTIONS" {
			fmt.Println(context.Request.Header)
			context.AbortWithStatus(200)
		} else {
			context.Next()
		}
	}
}

// 初始化路由
func (t *LoginWebManagerImpl) InitializeRouting(r *gin.Engine) {
	//登录 /api/login
	/*
		api := r.Group("/api")
		{
		}
	*/
	t.r.POST("/login", func(c *gin.Context) {
		// 1. 初始化 Protobuf 请求结构体
		req := &pb.Net_Login_Entry_LoginReq{}
		ret := &pb.Net_Login_Entry_LoginRet{}
		// 2. 解析 JSON 请求体到结构体
		// 注意：客户端必须设置 Header: Content-Type: application/json
		if err := c.ShouldBindJSON(req); err != nil {
			// 解析失败，返回详细错误信息
			ret.Ret = -1
			c.JSON(http.StatusOK, ret)
			return
		}
		ret, err := t.loginEntryManager.Login(req)
		if err != nil {
			return
		}
		// 直接返回JSON
		c.JSON(http.StatusOK, ret)
	})
	//登出
	t.r.GET("/logout", func(c *gin.Context) {
		req := &pb.Net_Login_Entry_LogoutReq{}
		ret, err := t.loginEntryManager.Logout(req)
		if err != nil {
			return
		}
		// 直接返回JSON
		c.JSON(http.StatusOK, ret)
	})
	// 返回简单的JSON对象
	t.r.GET("/games", func(c *gin.Context) {

		// 直接返回JSON
		c.JSON(http.StatusOK, gin.H{
			"name":  "张三",
			"age":   25,
			"email": "zhangsan@example.com",
		})
	})

}

// 获取游戏列表
func (t *LoginWebManagerImpl) xxa() {

}

// 踢人下线
func (t *LoginWebManagerImpl) KickUser() {

}
