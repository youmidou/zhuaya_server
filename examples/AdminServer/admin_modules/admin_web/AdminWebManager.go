package admin_web

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
	"time"
)

/*
	代理网关管理器

author:yh 2025.07.22
功能：
1:以gin做http服务
2:负载均衡GameServer
3:
4:
*/
type AdminWebManager interface {
	interfaces.Module
}

func NewAdminWebManager(app pitaya.Pitaya) AdminWebManager {
	return &AdminWebManagerImpl{app: app}
}

type AdminWebManagerImpl struct {
	modules.Base
	app pitaya.Pitaya

	r *gin.Engine
}

func (t *AdminWebManagerImpl) Init() error {

	return nil
}

// 初始化后
func (t *AdminWebManagerImpl) AfterInit() {
	ctx := context.Background()
	logger := pitaya.GetDefaultLoggerFromCtx(ctx)

	serverId := t.app.GetServerID()
	servers := t.app.GetServers()

	game, err := t.app.GetServersByType("Game") //t.app.GetServerByID("Game")
	if err != nil {
	}
	if len(servers) == 0 || game != nil {

	}
	logger.Info("<UNK>serverId....%s", serverId)

	go t.Start()
}

func (t *AdminWebManagerImpl) Start() {
	ctx := context.Background()
	logger := pitaya.GetDefaultLoggerFromCtx(ctx)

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
		for true {
			if !t.app.IsRunning() {
				time.Sleep(1 * time.Second)
				continue
			}
			err := t.r.Run(":1477")
			if err != nil {
				logger.Error(err.Error())
			}
		}

	}()

}

// 初始化路由
func (t *AdminWebManagerImpl) InitializeRouting(r *gin.Engine) {
	t.r.GET("/games", func(c *gin.Context) {
		c.HTML(http.StatusOK, "zh/base.html", gin.H{
			"title":   "游戏",
			"content": "games",
		})
	})
	//获取所有游戏服务器列表
	t.r.POST("/allGames", func(c *gin.Context) {
		c.HTML(http.StatusOK, "zh/base.html", gin.H{
			"title":   "游戏",
			"content": "games",
		})
	})
	//获取指定游戏服务器在线人数
	t.r.POST("/games2", func(c *gin.Context) {
		c.HTML(http.StatusOK, "zh/base.html", gin.H{
			"title":   "游戏",
			"content": "games",
		})
	})
	//获取所有游戏服务器在线人数
	t.r.POST("/games3", func(c *gin.Context) {
		c.HTML(http.StatusOK, "zh/base.html", gin.H{
			"title":   "游戏",
			"content": "games",
		})
	})
}

// 踢人下线
func (t *AdminWebManagerImpl) KickUser() {

}
func (t *AdminWebManagerImpl) CORS() gin.HandlerFunc {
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
