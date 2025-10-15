package ymd_dataaccess

import (
	"fmt"
	"time"

	"ricebean/pkg/ymd_dataaccess/ymd_mongo"
	"ricebean/pkg/ymd_dataaccess/ymd_mysql"
	"ricebean/pkg/ymd_dataaccess/ymd_redis"
)

// ExampleUsage 展示如何使用YmdDataAccessBase的示例
func ExampleUsage() {
	// 1. 创建配置信息
	dataAccessInfo := &DataAccessInfo{
		MysqlInfo: &ymd_mysql.MysqlInfo{
			Address:  "127.0.0.1:3306",
			Root:     "root",
			Password: "12345678",
			Database: "game_db",
		},
		RedisInfo: &ymd_redis.RedisInfo{
			Addr:         "127.0.0.1:6379",
			Password:     "",
			DB:           0,
			MaxRetries:   3,
			PoolSize:     10,
			MinIdleConns: 5,
		},
		MongoInfo: &ymd_mongo.MongoDBInfo{
			Address:  "127.0.0.1:27017",
			Root:     "admin",
			Password: "password",
			Database: "game_logs",
		},
	}

	// 2. 创建数据访问基础实例（这里需要传入真实的pitaya实例）
	dataAccess := NewYmdDataAccessBase(dataAccessInfo)

	// 3. 初始化
	err := dataAccess.Init()
	if err != nil {
		fmt.Printf("初始化失败: %v\n", err)
		return
	}

	// 4. 初始化后执行
	dataAccess.AfterInit()

	// 5. 使用缓存功能
	// 设置缓存数据（不强制存储到MySQL）
	err = dataAccess.SetCache("user:1001", map[string]interface{}{
		"id":        1001,
		"name":      "玩家1",
		"level":     10,
		"exp":       1000,
		"lastLogin": time.Now(),
	}, false)
	if err != nil {
		fmt.Printf("设置缓存失败: %v\n", err)
	}

	// 设置缓存数据（强制存储到MySQL）
	err = dataAccess.SetCache("user:1002", map[string]interface{}{
		"id":        1002,
		"name":      "玩家2",
		"level":     20,
		"exp":       2000,
		"lastLogin": time.Now(),
	}, true)
	if err != nil {
		fmt.Printf("设置缓存失败: %v\n", err)
	}

	// 6. 获取缓存数据
	if value, exists := dataAccess.GetCache("user:1001"); exists {
		fmt.Printf("获取到缓存数据: %+v\n", value)
	}

	// 7. 获取缓存统计信息
	stats := dataAccess.GetCacheStats()
	fmt.Printf("缓存统计: %+v\n", stats)

	// 8. 获取数据库客户端
	redisClient := dataAccess.GetRedisClient()
	if redisClient != nil {
		// 使用Redis客户端
		err = redisClient.Set("test_key", "test_value", time.Hour)
		if err != nil {
			fmt.Printf("Redis操作失败: %v\n", err)
		}
	}

	mysqlClient := dataAccess.GetMysqlClient()
	if mysqlClient != nil {
		// 使用MySQL客户端
		db, _ := mysqlClient.GetDBSession()
		if db != nil {
			fmt.Println("MySQL连接成功")
		}
	}

	mongoClient := dataAccess.GetMongoClient()
	if mongoClient != nil {
		// 使用MongoDB客户端
		collection := mongoClient.GetCollection("user_logs")
		if collection != nil {
			fmt.Println("MongoDB集合获取成功")
		}
	}

	// 9. 设置同步间隔（可选）
	dataAccess.SetSyncInterval(10 * time.Minute) // 改为10分钟同步一次

	// 10. 强制同步到MySQL
	err = dataAccess.ForceSyncToMysql()
	if err != nil {
		fmt.Printf("强制同步失败: %v\n", err)
	}

	// 11. 获取所有缓存键
	keys := dataAccess.GetCacheKeys()
	fmt.Printf("所有缓存键: %v\n", keys)

	// 12. 关闭前执行（在实际应用中，这通常由框架自动调用）
	dataAccess.BeforeShutdown()

	// 13. 关闭
	err = dataAccess.Shutdown()
	if err != nil {
		fmt.Printf("关闭失败: %v\n", err)
	}
}

// DataAccessManager 示例：继承YmdDataAccessBase的具体实现
type DataAccessManager struct {
	YmdDataAccessBase
}

// NewDataAccessManager 创建数据访问管理器
func NewDataAccessManager(dataAccessInfo *DataAccessInfo) *DataAccessManager {
	return &DataAccessManager{
		YmdDataAccessBase: NewYmdDataAccessBase(dataAccessInfo),
	}
}

// SaveUser 保存用户数据的具体实现
func (dm *DataAccessManager) SaveUser(userID string, userData interface{}) error {
	// 1. 先保存到缓存
	err := dm.SetCache(fmt.Sprintf("user:%s", userID), userData, false)
	if err != nil {
		return fmt.Errorf("保存用户数据到缓存失败: %v", err)
	}

	// 2. 如果有Redis客户端，也保存到Redis
	if redisClient := dm.GetRedisClient(); redisClient != nil {
		// 这里可以添加Redis存储逻辑
	}

	return nil
}

// LoadUser 加载用户数据的具体实现
func (dm *DataAccessManager) LoadUser(userID string) (interface{}, error) {
	// 1. 先从缓存读取
	if value, exists := dm.GetCache(fmt.Sprintf("user:%s", userID)); exists {
		return value, nil
	}

	// 2. 缓存没有，从Redis读取
	if redisClient := dm.GetRedisClient(); redisClient != nil {
		// 这里可以添加Redis读取逻辑
	}

	// 3. Redis没有，从MySQL读取
	if mysqlClient := dm.GetMysqlClient(); mysqlClient != nil {
		// 这里可以添加MySQL读取逻辑
	}

	return nil, fmt.Errorf("用户数据不存在: %s", userID)
}

// ForceSaveUser 强制保存用户数据到MySQL
func (dm *DataAccessManager) ForceSaveUser(userID string, userData interface{}) error {
	// 强制存储到MySQL
	err := dm.SetCache(fmt.Sprintf("user:%s", userID), userData, true)
	if err != nil {
		return fmt.Errorf("强制保存用户数据失败: %v", err)
	}

	return nil
}
