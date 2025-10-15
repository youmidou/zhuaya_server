package admin_dataaccess

import "ricebean/pkg/ymd_dataaccess"

func NewMysqlModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *MysqlModule {
	t := &MysqlModule{dataAccess: dataAccess}
	return t
}

type MysqlModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}
