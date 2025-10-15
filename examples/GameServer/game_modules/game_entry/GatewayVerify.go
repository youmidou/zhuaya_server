package game_entry

import (
	"context"
	pitaya "ricebean/pkg"
	"ricebean/pkg/constants"
	pcontext "ricebean/pkg/context"
	"ricebean/pkg/session"
)

func NewGatewayVerify(app pitaya.Pitaya) *GatewayVerify {
	t := &GatewayVerify{app: app}
	return t
}

/*
	网关路由验证

author:yh 2025.07.10
设计目的:

	1:验证网关接收每一条路由消息的认证
	2:允许路由消息直接访问任何子服务器 在次拦截验证判断依据是 userId是否有效；
	3:实现网关接收消息直接rpc转发指定子节点
*/
type GatewayVerify struct {
	app pitaya.Pitaya
}

// 首次登录验证器
func (t *GatewayVerify) Init() {

}

// 首次登录验证器
func (t *GatewayVerify) FirstLoginValidator(data *session.HandshakeData) error {

	return nil
}

// 本地消息验证器之前
func (t *GatewayVerify) LocalMessageValidatorBefore(ctx context.Context, in interface{}) (c context.Context, out interface{}, err error) {
	//logger := pitaya.GetDefaultLoggerFromCtx(ctx)
	/*
		route := pcontext.GetFromPropagateCtx(ctx, constants.RouteKey)
		//RequestId := pcontext.GetFromPropagateCtx(ctx, constants.RequestIDKey)

			if route != message.GetRouteByMsgId(int32(pb.Cmd_Login_Auth_Login)) &&
				route != message.GetRouteByMsgId(int32(pb.Cmd_Login_KeepAlive)) {

				s := t.app.GetSessionFromCtx(ctx)
				uId := s.UID()
				if uId == "" {
					return ctx, nil, nil
				}
			}
	*/
	//logger.Debugf("xxxxx %s", "")

	return ctx, in, nil
}

// 本地--返回消息验证
func (t *GatewayVerify) LocalMessageValidatorAfter(ctx context.Context, out interface{}, err error) (interface{}, error) {
	route := pcontext.GetFromPropagateCtx(ctx, constants.RouteKey)
	RequestId := pcontext.GetFromPropagateCtx(ctx, constants.RequestIDKey)
	if route == nil && RequestId == nil {

	}
	return out, err
}

// 远程--消息验证
func (t *GatewayVerify) RemoteMessageValidatorBefore(ctx context.Context, in interface{}) (c context.Context, out interface{}, err error) {

	return ctx, in, nil
}

// 远程--返回消息验证
func (t *GatewayVerify) RemoteMessageValidatorAfter(ctx context.Context, out interface{}, err error) (interface{}, error) {

	return out, err
}
