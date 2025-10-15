package game_subgame_zjh

import "ricebean/z_tools/ProtoToCS/Protocal/pb"

func NewZJHUser(userId string, userName string) *ZJHUser {
	t := &ZJHUser{userId: userId, NickName: userName}
	t.Init()
	return t
}

type ZJHUser struct {
	userId   string //用户Id
	NickName string //昵称
	Coins    int64  //当前金币
	ChairId  int32  //椅子Id

	isPass       bool //是否弃牌
	isKanPai     bool //是否看牌
	isAutoKanPai bool //自动看牌
	isAutoGenZhu bool //是否自动根注

	isOffline bool //是否离线

	Cards   []int32
	isLeave bool
}

func (t *ZJHUser) Init() {

}
func (t *ZJHUser) Reset() {
	t.isPass = false // 是否弃牌
	t.isKanPai = false
	t.isAutoKanPai = false
	t.isAutoGenZhu = false
	t.isOffline = false
}

// 设置离线
func (t *ZJHUser) SetOffline(isOffline bool) {
	t.isOffline = isOffline
}
func (t *ZJHUser) SetPass(isPass bool) {
	t.isPass = isPass
}
func (t *ZJHUser) GetPass() bool {
	return t.isPass
}

func (t *ZJHUser) GetZJHUserInfo() *pb.Base_Game_ZJH_UserInfo {

	d := &pb.Base_Game_ZJH_UserInfo{}
	d.UserId = t.userId
	d.NickName = t.NickName
	d.Coins = t.Coins
	d.IsOffline = t.isOffline
	d.ChairId = t.ChairId
	d.IsKanPai = t.isKanPai
	d.Cards = t.Cards //牌数组

	return d
}

func (t *ZJHUser) IsGameing() bool {
	return t.isPass
}

func (t *ZJHUser) IsPass() bool {

	return t.isPass
}

// 是否离开 true:离开;false:在;
func (t *ZJHUser) IsLeave() bool {
	return t.isLeave
}
