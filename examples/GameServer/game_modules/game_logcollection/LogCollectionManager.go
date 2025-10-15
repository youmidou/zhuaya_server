package game_logcollection

import (
	"errors"
	"fmt"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/ymd_dataaccess"
	"ricebean/pkg/ymd_dataaccess/ymd_mysql"
	"ricebean/pkg/ymd_dataaccess/ymd_redis"
	"time"
)

type LogCollectionManager interface {
	interfaces.Module
}

func NewLogCollectionManager(app pitaya.Pitaya) LogCollectionManager {
	t := &LogCollectionManagerImpl{app: app}
	return t
}

/*
	日志访问管理器

说明:

	LogCollectionManager 同时管理 Redis + MySQL + Mongo

规则：
1:每次读取数据先读取rides没有在读取mysql;
2:每次存储数据先存rides 如果有强制存储则设置isMysql=true;
3:定时每15分钟存储一次mysql数据库；
4:当触发关闭时触发 储存所有修改没有存储的数进行保存
*/
type LogCollectionManagerImpl struct {
	component.Base
	app            pitaya.Pitaya
	dataAccessInfo *ymd_dataaccess.DataAccessInfo
	dataAccess     ymd_dataaccess.YmdDataAccessBase
}

func (t *LogCollectionManagerImpl) Init() error {
	//TODO implement me
	// 1. 创建配置信息
	t.dataAccessInfo = &ymd_dataaccess.DataAccessInfo{
		MysqlInfo: &ymd_mysql.MysqlInfo{
			Address:         "127.0.0.1:3306",
			Root:            "root",
			Password:        "12345678",
			Database:        "ymd_game",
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
	//注册表自动迁移 创建表结构
	//t.dataAccess.AutoMigrate(&dbtable.DBRole{}, &dbtable.DBInbox{})
	// 3. 初始化
	err := t.dataAccess.Init()
	if err != nil {
		return errors.New(fmt.Sprintf("initializing LogCollectionManager fail: %v\n", err))
	}

	return nil
}

// 关闭时候调度
func (t *LogCollectionManagerImpl) Shutdown() error {
	//TODO implement me
	if t.dataAccess != nil {
		t.dataAccess.Close()
	}
	return nil
}

func (t *LogCollectionManagerImpl) LogData(str string) {

}
