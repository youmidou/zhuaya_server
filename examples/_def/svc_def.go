package _def

// ---进程服务器定义----
const (
	LoginServer        = "Login"        //代理服务器
	GameServer         = "Game"         //游戏服务器
	AdminServer        = "Admin"        //后台管理服务器
	LogCollectorServer = "LogCollector" //日志搜集服务器
)

//#region ======TODO LoginServer====登录服务器=====================================

// ----登录服务器----模块----------------
const (
	LoginDataAccessManager        = "LoginDataAccessManager"
	LoginUserManager              = "LoginUserManager"
	LoginEntryManager             = "LoginEntryManager"             //登录入口管理器
	LoginGameLoadBalancingManager = "LoginGameLoadBalancingManager" //游戏服负载均衡管理器
	LoginWebManager               = "LoginWebManager"               //代理web管理器
)

// ----登录处理服务--------------------
const (
	LoginHandle = "Login_Handle" //内部代理服务器
)

//#endregion ====================================================================

//#region ======TODO GameServer====游戏服务器=====================================

// ----游戏服----模块----------------
const (
	//InternalComm      = "InternalComm" //内部通讯
	ConfigManager     = "ConfigManager"
	DataAccessManager = "DataAccessManager"
	GameUserManager   = "GameUserManager"

	GameEntryManager = "GameEntryManager" //登录模块
	MailManager      = "MailManager"
	RankManager      = "RankManager"
	ActivityManager  = "ActivityManager"
	ShopManager      = "ShopManager"
	RoomManager      = "RoomManager"
	ThemeManager     = "ThemeManager"
	AdminManager     = "AdminManager"

	ZJHManager = "ZJHManager" //子游戏
)

// ----游戏服----服务----------------
const (
	GameEntrySvc = "GameEntry"
	ShopSvc      = "Shop"
	ActivitySvc  = "Activity"
	RankSvc      = "Rank"
	RoomSvc      = "Room"
	AdminSvc     = "Admin"
)

//#endregion ====================================================================

//#region ======TODO AdminServer====游戏后台服务器=====================================

// ----游戏后台服----模块----------------
const (
	AdminConfigManager     = "AdminConfigManager"
	AdminDataAccessManager = "AdminDataAccessManager"
	AdminGameLoginManager  = "AdminGameLoginManager"
	AdminRechargeManager   = "AdminRechargeManager" //充值模块管理器
	AdminWebManage         = "AdminWebManage"       //web模块管理器
)

// ----游戏后台服----服务----------------
const (
	InternalAdminSvc = "InternalAdminSvc"
)

//#endregion ====================================================================
