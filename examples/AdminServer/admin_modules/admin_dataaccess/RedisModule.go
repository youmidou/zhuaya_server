package admin_dataaccess

import (
	"encoding/json"
	"fmt"
	"ricebean/pkg/ymd_dataaccess"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

func NewRedisModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *RedisModule {
	t := &RedisModule{dataAccess: dataAccess}
	return t
}

type RedisModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}

func (t *RedisModule) GetGameInfoByUserId(userId string) (*pb.Base_Login_User_LoginUserInfo, error) {
	key := fmt.Sprintf("UserToGame:%s", userId)
	str, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	gameInfo := &pb.Base_Login_User_LoginUserInfo{}
	err = json.Unmarshal([]byte(str), gameInfo)
	if err != nil {
		return nil, err
	}
	return gameInfo, nil
}
