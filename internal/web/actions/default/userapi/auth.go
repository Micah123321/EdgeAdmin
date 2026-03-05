package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/default/index/loginutils"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/helpers"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"net/http"
)

type LoginAction struct {
	UserAPIAction
}

func (a *LoginAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserPortal(), "user_portal") {
		return
	}

	resp, err := a.RPC().UserRPC().LoginUser(a.SystemContext(), &pb.LoginUserRequest{
		Username: a.stringParam("username"),
		Password: a.stringParam("password"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}
	if resp == nil || !resp.IsOk || resp.UserId <= 0 {
		message := "登录失败"
		if resp != nil && len(resp.Message) > 0 {
			message = resp.Message
		}
		a.FailJSON(http.StatusUnauthorized, message)
		return
	}

	_, err = helpers.CreateUserAPISession(&a.ActionObject, resp.UserId, a.boolParam("remember"))
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	userResp, err := a.RPC().UserRPC().FindEnabledUser(a.RPC().UserContext(resp.UserId), &pb.FindEnabledUserRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"user":     serializeUser(userResp.User),
		"features": a.FeaturePayload(),
	})
}

type RegisterAction struct {
	UserAPIAction
}

func (a *RegisterAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserPortal(), "user_portal") {
		return
	}
	if !a.RequireFeature(configloaders.ShowRegistration(), "registration") {
		return
	}

	resp, err := a.RPC().UserRPC().RegisterUser(a.SystemContext(), &pb.RegisterUserRequest{
		Username: a.stringParam("username"),
		Password: a.stringParam("password"),
		Mobile:   a.stringParam("mobile"),
		Email:    a.stringParam("email"),
		Fullname: a.stringParam("fullname"),
		Ip:       loginutils.RemoteIP(&a.ActionObject),
		Source:   "edge-user",
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	if resp.UserId > 0 && !resp.RequireEmailVerification {
		_, err = helpers.CreateUserAPISession(&a.ActionObject, resp.UserId, false)
		if err != nil {
			a.ErrorJSON(err)
			return
		}
	}

	a.SuccessJSON(map[string]any{
		"userId":                   resp.UserId,
		"requireEmailVerification": resp.RequireEmailVerification,
		"features":                 a.FeaturePayload(),
	})
}

type LogoutAction struct {
	UserAPIAction
}

func (a *LogoutAction) RunPost(params struct{}) {
	err := helpers.DeleteUserAPISession(&a.ActionObject)
	if err != nil {
		a.ErrorJSON(err)
		return
	}
	a.SuccessJSON(map[string]any{
		"loggedOut": true,
	})
}
