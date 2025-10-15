package game_dataaccess

import (
	"fmt"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	dbtable2 "ricebean/examples/LoginServer/login_modules/login_dataaccess/dbtable"
	"ricebean/framework/sys_json"
	"ricebean/pkg/ymd_dataaccess"
	"time"
)

func NewRedisModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *RedisModule {
	t := &RedisModule{dataAccess: dataAccess}
	return t
}

type RedisModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}

func (t *RedisModule) GetDBUserByUserId(userId int64) (*dbtable2.DBUser, error) {
	key := fmt.Sprintf("user:%d", userId)
	dbuser := &dbtable2.DBUser{}
	userstr, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	err = sys_json.UnmarshalFromString(userstr, dbuser)
	if err != nil {
	}
	return dbuser, nil
}

// 保存DBUser到Rides数据库
func (t *RedisModule) SetDBUserByUserId(userId string, dbUser *dbtable2.DBUser) error {
	key := fmt.Sprintf("user:%d", userId)
	//有效期5天
	err := t.dataAccess.GetRedisClient().Set(key, dbUser, 5*24*time.Hour)
	if err != nil {
		return err
	}
	return nil
}

// 保存游戏角色信息
func (t *RedisModule) SaveGameUser(dbGameUser *dbtable.DataGameUser) error {
	userId := dbGameUser.UserId
	key := fmt.Sprintf("gameuser:%s", userId)
	//有效期5天
	err := t.dataAccess.GetRedisClient().Set(key, dbGameUser, 5*24*time.Hour)
	if err != nil {
		return err
	}
	return nil
}
