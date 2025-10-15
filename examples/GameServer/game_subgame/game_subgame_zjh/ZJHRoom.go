package game_subgame_zjh

import (
	"github.com/emirpasic/gods/v2/lists/arraylist"
	_ "github.com/emirpasic/gods/v2/lists/arraylist"
	_ "github.com/emirpasic/gods/v2/maps/treemap"
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/GameServer/game_modules/game_room"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/logger"
	"ricebean/pkg/timer"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"time"
)

/*
	zjh房间

1:ZJHRoomImplConfig;
2:;
*/
func NewZJHRoomImpl(app pitaya.Pitaya, RoomId int32, HomeownerId string, RoomLevel int32) game_include.ZJHRoom {
	t := &ZJHRoomImpl{app: app}
	t.roleList = arraylist.New[*ZJHUser]()
	t.roomInfo = &pb.Base_Game_ZJH_RoomInfo{
		RoomId:      RoomId,      //房间Id
		HomeownerId: HomeownerId, //房主
		RoomLevel:   RoomLevel,   //房间等级 0:初级;2:中级;3:高级;
	}
	t.Init()
	return t
}

type ZJHRoomImpl struct {
	game_room.BaseRoomImpl
	app               pitaya.Pitaya
	roomInfo          *pb.Base_Game_ZJH_RoomInfo //房间信息
	roleList          *arraylist.List[*ZJHUser]
	dataAccessManager game_dataaccess.DataAccessManager
	timer2            *timer.Timer

	//roles2   *treemap.Map[int32, *ZJHUser]
}

func (t *ZJHRoomImpl) GetRoomId() int32 {
	//TODO implement me
	return t.roomInfo.RoomId
}

func (t *ZJHRoomImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)
	//15分钟存数Mysql据库
	t.timer2 = pitaya.NewTimer(time.Second*60*15, func() {
		logger.Log.Info("save all game user data to mysql ...")
		//t.SaveAllGameUser()
	})
	return nil
}

func (t *ZJHRoomImpl) GameOver() {

}

// 创建房间
func (t *ZJHRoomImpl) CreateRoom() game_include.ZJHRoom {

	return nil
}

// 获取房间信息
func (t *ZJHRoomImpl) GetRoomInfo() *pb.Base_Game_ZJH_RoomInfo {
	//d.HomeownerId = t.roomInfo.HomeownerId
	//var roleInfos []*pb.Base_Game_ZJH_UserInfo
	/*
		t.roles.Each(func(k int32, v *ZJHUser) {
			roleInfos = append(roleInfos, v.GetZJHUserInfo())
		})
	*/
	return t.roomInfo
}

// 加入房间
func (t *ZJHRoomImpl) JoinRoom(userId string) error {
	return t.BaseRoomImpl.JoinRoom(userId)
}

// 离开房间
func (t *ZJHRoomImpl) LeaveRoom(userId string) error {
	return t.BaseRoomImpl.LeaveRoom(userId)
}

// ---------------------------------------------------------------
// 发牌
func (t *ZJHRoomImpl) faAnPai() {
	logger.Log.Debugf("开始发牌")
	list := t.GetCurRoles()
	it := list.Iterator()
	count := 0
	for it.Next() {
		count++
		//index := it.Index()
		//value := it.Value()
		//t.dataAccessManager.Get
	}
}

func (t *ZJHRoomImpl) KanPai() error {
	return nil
}
func (t *ZJHRoomImpl) findAllOtherRoles(userId string) *arraylist.List[*ZJHUser] {
	otherRoles := arraylist.New[*ZJHUser]()

	it := t.roleList.Iterator()
	count := 0
	for it.Next() {
		count++
		//index := it.Index()
		value := it.Value()
		if value.userId != userId {
			otherRoles.Add(value)
		}
	}
	return otherRoles
}

// 获取当前牌桌角色列表
func (t *ZJHRoomImpl) GetCurRoles() *arraylist.List[*ZJHUser] {
	otherRoles := arraylist.New[*ZJHUser]()

	it := t.roleList.Iterator()
	count := 0
	for it.Next() {
		count++
		//index := it.Index()
		value := it.Value()
		if value.IsGameing() && !value.IsPass() {
			otherRoles.Add(value)
		}
	}
	// 1. 按Score升序排序（从小到大）
	otherRoles.Sort(t.chairIDComparator)
	return otherRoles
}

// 获取所有角色列表
func (t *ZJHRoomImpl) GetAllRoles() *arraylist.List[*ZJHUser] {
	otherRoles := arraylist.New[*ZJHUser]()

	it := t.roleList.Iterator()
	count := 0
	for it.Next() {
		count++
		//index := it.Index()
		value := it.Value()
		if !value.IsLeave() {
			otherRoles.Add(value)
		}
	}
	// 1. 按Score升序排序（从小到大）
	otherRoles.Sort(t.chairIDComparator)
	return otherRoles
}

// 椅子Id比较器--排序
func (t *ZJHRoomImpl) chairIDComparator(a, b *ZJHUser) int {
	// 比较器规则：返回-1（a在前）、0（相等）、1（b在前）
	if a.ChairId < b.ChairId {
		return -1
	} else if a.ChairId > b.ChairId {
		return 1
	}
	return 0
}
