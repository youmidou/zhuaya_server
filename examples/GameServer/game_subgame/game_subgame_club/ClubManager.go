package game_subgame_club

import (
	"ricebean/examples/GameServer/game_include"
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

func NewClubManager(app pitaya.Pitaya) game_include.ClubManager {
	return &ClubManager{app: app}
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

type ClubManager struct {
	modules.Base
	app pitaya.Pitaya
}

func (t *ClubManager) Init() error {

	return nil
}
func (t *ClubManager) CreateClubRoom() error {

	return nil
}
func (t *ClubManager) GetClubRoomInfo() error {
	return nil
}
