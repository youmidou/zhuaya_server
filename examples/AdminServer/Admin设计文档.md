    AdminServer:游戏后台管理服务
author:yh 2025.08.13

规则：

    AdminServer={
        admin_include={}
        admin_modules={
            admin_dataaccess={}
            admin_login={}//登录模块
            admin_recharge={}//充值系统模块
            admin_xxx={}//留存

            admin_web={}//web gin服务模块
        }
        admin_handle={
            admin_handle
            xxxx_handle
        }

    }
AdminWebManager: web gin 启动模块