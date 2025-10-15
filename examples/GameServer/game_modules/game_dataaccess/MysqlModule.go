package game_dataaccess

import (
	"errors"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	dbtable2 "ricebean/examples/LoginServer/login_modules/login_dataaccess/dbtable"
	"ricebean/pkg/ymd_dataaccess"
)

func NewMysqlModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *MysqlModule {
	t := &MysqlModule{
		dataAccess: dataAccess,
	}
	return t
}

type MysqlModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}

func (t *MysqlModule) GetDBUserById(id string) *dbtable2.DBUser {

	return nil
}

func (t *MysqlModule) SaveGameUser(gameUser *dbtable.DataGameUser) error {
	dbSession, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return err
	}

	result := dbSession.Save(gameUser.DBRole)
	if result.Error != nil {
		dbSession.Rollback()
		return errors.New("GameUser.DBRole Save fail")
	}
	result = dbSession.Save(gameUser.DBInbox)
	if result.Error != nil {
		dbSession.Rollback()
		return errors.New("GameUser.DBInbox Save fail")
	}
	dbSession.Commit()

	return nil
}
