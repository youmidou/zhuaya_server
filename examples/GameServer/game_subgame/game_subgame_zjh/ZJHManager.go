package game_subgame_zjh

import (
	"context"
	"fmt"
	"github.com/emirpasic/gods/v2/maps/treemap"
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

func NewZJHManager(app pitaya.Pitaya) game_include.ZJHManager {
	return &ZJHManagerImpl{app: app}
}

/*
	zjh

author:yh 2025.09.29:22:34
规则：
1:;
2:;
3:；
4:;
*/

type ZJHManagerImpl struct {
	modules.Base
	app               pitaya.Pitaya
	dataAccessManager game_dataaccess.DataAccessManager
}

func (t *ZJHManagerImpl) Init() error {

	t.dataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)

	ctx := context.Background()
	//zjh-RoomIdByUserId 通过uid找到房间号
	//zjh-UserIdByRoomId 通过房间号找到uid
	//房间列表
	t.app.GroupCreate(ctx, "zjh-room")
	//房间用户列表
	t.app.GroupCreate(ctx, "zjh-user")

	// 初始化 TreeMap（使用 string 类型 key）
	tm := treemap.New[string, int]()
	tm.Put("a", 1)

	//t.app.GroupAddMember(ctx, "zjh-room", "zjh")
	//t.app.GroupMembers(ctx, "zjh-room")
	return nil
}

func (t *ZJHManagerImpl) CreateRoom(userId string) game_include.ZJHRoom {
	ctx := context.Background()
	//var err error
	roomId := fmt.Sprintf("zjh-room:%s", userId)
	isOk, _ := t.app.GroupContainsMember(ctx, "zjh-room", roomId)
	if isOk {
		return nil //, errors.New("已经有房间")
	}
	//----创建房间---------------
	t.app.GroupAddMember(ctx, "zjh-room", roomId)
	t.app.GroupAddMember(ctx, roomId, userId)

	return &ZJHRoomImpl{}
}

// 用户Id获取房间
func (t *ZJHManagerImpl) GetRoomByUserId(userId string) game_include.ZJHRoom {

	return nil
}

// 房间号获取房间
func (t *ZJHManagerImpl) GetRoomByRoomId(roomId int32) game_include.ZJHRoom {

	return nil
}
