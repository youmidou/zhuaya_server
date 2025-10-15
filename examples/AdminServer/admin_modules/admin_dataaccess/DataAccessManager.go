package admin_dataaccess

import (
	"context"
	"errors"
	"fmt"
	"ricebean/examples/AdminServer/admin_modules/admin_dataaccess/dbtable"
	"ricebean/examples/AdminServer/admin_modules/admin_user"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/ymd_dataaccess"
	"ricebean/pkg/ymd_dataaccess/ymd_mysql"
	"ricebean/pkg/ymd_dataaccess/ymd_redis"
	"time"
)

type DataAccessManager interface {
	interfaces.Module
	CreateAdminUser(ctx context.Context, user *admin_user.AdminUser)
	DeleteAdminUser()
	InitAdminUser()
	SaveAdminUser(ctx context.Context, user *admin_user.AdminUser)
}

func NewDataAccessManager(app pitaya.Pitaya) DataAccessManager {
	t := &DataAccessManagerImpl{app: app}
	return t
}

/*
	admin-数据访问管理器

author:yh 2025.08.25
规则
1:访问DataAccessServer服务
2:;
*/
type DataAccessManagerImpl struct {
	component.Base
	app            pitaya.Pitaya
	dataAccessInfo *ymd_dataaccess.DataAccessInfo
	dataAccess     ymd_dataaccess.YmdDataAccessBase
	redisModule    *RedisModule
	mysqlModule    *MysqlModule
}

func (t *DataAccessManagerImpl) Init() error {
	// 1. 创建配置信息
	t.dataAccessInfo = &ymd_dataaccess.DataAccessInfo{
		MysqlInfo: &ymd_mysql.MysqlInfo{
			Address:         "127.0.0.1:3306",
			Root:            "root",
			Password:        "12345678",
			Database:        "ymd_admin",
			MaxOpenConns:    100,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 1 * time.Minute,
			MaxRetries:      3,
			RetryInterval:   5 * time.Second,
			ConnectTimeout:  10 * time.Second,
		},
		RedisInfo: &ymd_redis.RedisInfo{
			Addr:         "127.0.0.1:6378", //"127.0.0.1:6379",
			Password:     "",
			DB:           0,
			MaxRetries:   3,
			PoolSize:     10,
			MinIdleConns: 5,
		},
		/*
			MongoInfo: &ymd_mongo.MongoDBInfo{
				Address:  "127.0.0.1:27017",
				Root:     "admin",
				Password: "password",
				Database: "game_logs",
			},
		*/
	}
	t.dataAccess = ymd_dataaccess.NewYmdDataAccessBase(t.dataAccessInfo)
	//注册表自动迁移
	t.dataAccess.AutoMigrate(&dbtable.DBAdminUser{})
	// 3. 初始化
	err := t.dataAccess.Init()
	if err != nil {
		return errors.New(fmt.Sprintf("initializing DataAccessManager fail: %v\n", err))
	}

	t.redisModule = NewRedisModule(t.dataAccess)
	t.mysqlModule = NewMysqlModule(t.dataAccess)

	return nil
}

func (t *DataAccessManagerImpl) Shutdown() error {
	//TODO implement me

	return nil
}

// --------------------------------------------------------------------
// 创建User
func (t *DataAccessManagerImpl) CreateAdminUser(ctx context.Context, user *admin_user.AdminUser) {
	//TODO implement me

}

func (t *DataAccessManagerImpl) DeleteAdminUser() {
	//TODO implement me

}

func (t *DataAccessManagerImpl) InitAdminUser() {
	//TODO implement me

}

// 保存用户
func (t *DataAccessManagerImpl) SaveAdminUser(ctx context.Context, user *admin_user.AdminUser) {
	//TODO implement me

}
