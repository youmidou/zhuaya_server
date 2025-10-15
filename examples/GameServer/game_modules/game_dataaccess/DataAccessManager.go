package game_dataaccess

import (
	"errors"
	"fmt"
	"log"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	dbtable2 "ricebean/examples/LoginServer/login_modules/login_dataaccess/dbtable"
	"ricebean/framework/log4"
	"ricebean/framework/sys_json"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"ricebean/pkg/ymd_dataaccess"
	"ricebean/pkg/ymd_dataaccess/ymd_mysql"
	"ricebean/pkg/ymd_dataaccess/ymd_redis"
	"time"
)

type DataAccessManager interface {
	interfaces.Module

	GetDBUserByDeviceId(deviceId string) (*dbtable2.DBUser, error)

	//----------------------------------------------------------------
	GetDataGameUserByUserId(userId string) (*dbtable.DataGameUser, error)
	CreateDataGameUser(userId string) (*dbtable.DataGameUser, error)
	DeleteGameUser(userId string) error
	SaveGameUser(dbGameUser *dbtable.DataGameUser, isMysql bool) //保存
}

func NewDataAccessManager(app pitaya.Pitaya) DataAccessManager {
	t := &DataAccessManagerImpl{app: app}
	return t
}

/*
	数据访问管理器

说明:

	DataAccessManager 同时管理 Redis + MySQL + Mongo

规则：
1:每次读取数据先读取rides没有在读取mysql;
2:每次存储数据先存rides 如果有强制存储则设置isMysql=true;
3:定时每15分钟存储一次mysql数据库；
4:当触发关闭时触发 储存所有修改没有存储的数进行保存
*/
type DataAccessManagerImpl struct {
	component.Base
	app            pitaya.Pitaya
	dataAccessInfo *ymd_dataaccess.DataAccessInfo
	dataAccess     ymd_dataaccess.YmdDataAccessBase
	redisModule    *RedisModule
	mysqlModule    *MysqlModule
}

func (t *DataAccessManagerImpl) GetDataGameUserByUserId(userId string) (*dbtable.DataGameUser, error) {
	//TODO implement me
	return nil, nil
}

func (t *DataAccessManagerImpl) Init() error {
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
	t.dataAccess.AutoMigrate(&dbtable.DBRole{}, &dbtable.DBInbox{})
	// 3. 初始化
	err := t.dataAccess.Init()
	if err != nil {
		return errors.New(fmt.Sprintf("initializing DataAccessManager fail: %v\n", err))
	}

	t.redisModule = NewRedisModule(t.dataAccess)
	t.mysqlModule = NewMysqlModule(t.dataAccess)

	return nil
}

// 关闭时候调度
func (t *DataAccessManagerImpl) Shutdown() error {
	//TODO implement me
	if t.dataAccess != nil {
		t.dataAccess.Close()
	}
	return nil
}

// uuid登录
func (t *DataAccessManagerImpl) LoginByDeviceId(DeviceId string) (*dbtable2.DBUser, error) {
	var users []*dbtable2.DBUser
	var user *dbtable2.DBUser

	// 获取数据库实例
	dbSession, err := t.dataAccess.GetMysqlClient().GetDB()
	if err != nil {
		log.Fatalf("获取数据库实例失败: %v", err)
	}

	result := dbSession.Where("device_id = ?", DeviceId).Find(&users)
	if result.Error != nil {
		dbSession.Rollback()
		// 查询出错
		log4.Panic("LoginByDeviceId 查询出错" + result.Error.Error())
	} else if result.RowsAffected == 0 {
		return nil, err
	} else {
		//log4.Debug("有数据")
		user = users[0]
		dbSession.Commit()
		return user, err
	}
	return nil, err
}

// userId 获取DBUser
func (t *DataAccessManagerImpl) GetDBUserByUserId(userId string) (*dbtable2.DBUser, error) {
	//----rides------------------------------------------------
	key := fmt.Sprintf("user:%s", "111") //DeviceId
	dbuser := &dbtable2.DBUser{}
	userstr, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	err = sys_json.UnmarshalFromString(userstr, dbuser)
	if err != nil {
		return nil, err
	}
	//----------------------------------------------------------

	/*
		// 获取数据库实例
		dbSession, err := t.dataAccess.GetMysqlClient().GetDB()
		if err != nil {
			log.Fatalf("获取数据库实例失败: %v", err)
		}
	*/

	return nil, nil
}
func (t *DataAccessManagerImpl) SetDBUserByUserId(userId string, dbUser *dbtable2.DBUser) {
	t.redisModule.SetDBUserByUserId(userId, dbUser)
}

func (t *DataAccessManagerImpl) GetDBUserByDeviceId(deviceId string) (*dbtable2.DBUser, error) {

	db, err := t.dataAccess.GetMysqlClient().GetDB()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("GetUserByDeviceId(deviceId:%s)-> fail err:%v\n", deviceId, err))
	}
	dbUser := &dbtable2.DBUser{}
	db.Model(&dbtable2.DBUser{}).Where("device_id = ?", deviceId).Find(&dbUser)

	return dbUser, nil
}

// uuid创建User 绑定默认设备Id
func (t *DataAccessManagerImpl) CreateDataGameUser(userId string) (*dbtable.DataGameUser, error) {
	//TODO implement me
	/*
		DBPlayer, _ := t.redisModule.GetDBPlayer(userId)
		if DBPlayer != nil {
			return DBPlayer, nil
		}
	*/

	dbGameUser := dbtable.NewDataGameUser(userId)

	//----rides------------------------------------------------
	key := fmt.Sprintf("gameuser:%s", userId)

	gameUserStr, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	err = sys_json.UnmarshalFromString(gameUserStr, dbGameUser)
	if err != nil {
		return nil, err
	}
	//----------------------------------------------------------

	db, err := t.dataAccess.GetMysqlClient().GetDB()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("CreateUser->userId:%s fail:%v\n", userId, err))
	}
	dbuser := &dbtable2.DBUser{}
	dbuser.UserId = userId
	//dbuser.DeviceId = deviceId
	dbuser.FirstLogin = time.Now()
	dbuser.LastLogin = time.Now()
	dbuser.LastLogout = time.Now()

	db.Create(dbuser)
	return nil, nil
}

func (t *DataAccessManagerImpl) DeleteGameUser(userId string) error {
	//TODO implement me
	return nil
}

// 保存用户
func (t *DataAccessManagerImpl) SaveGameUser(dbGameUser *dbtable.DataGameUser, isMysql bool) {
	//TODO implement me
	err := t.redisModule.SaveGameUser(dbGameUser)
	if err != nil {
		logger.Log.Error(err.Error())
		return
	}
	if isMysql == false {
		return
	}
	//-----------------------------------------------
	err = t.mysqlModule.SaveGameUser(dbGameUser)
	if err != nil {
		logger.Log.Error(err.Error())
	}
}

//-----------------------------------------------------------------
/*
// 创建用户
func (t *DataAccessManagerImpl) CreateUser(ctx context.Context) {
	t.app.RPCTo(ctx, "dbserver", "Lobby.CreateUser", nil, nil)
}

// 删除用户
func (t *DataAccessManagerImpl) DeleteUser() {

}

// 初始化用户
func (t *DataAccessManagerImpl) InitUser() {

}

// 保存用户
func (t *DataAccessManagerImpl) SaveUser() {

}
*/
