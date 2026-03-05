package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

type MeAction struct {
	UserAPIAction
}

func (a *MeAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserPortal(), "user_portal") {
		return
	}

	userResp, err := a.RPC().UserRPC().FindEnabledUser(a.UserContext(), &pb.FindEnabledUserRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	dashboardResp, err := a.RPC().UserRPC().ComposeUserDashboard(a.UserContext(), &pb.ComposeUserDashboardRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	priceResp, err := a.RPC().UserRPC().FindUserPriceInfo(a.UserContext(), &pb.FindUserPriceInfoRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"user":      serializeUser(userResp.User),
		"dashboard": serializeDashboard(dashboardResp),
		"billing": map[string]any{
			"priceType":   priceResp.PriceType,
			"pricePeriod": priceResp.PricePeriod,
		},
		"features": a.FeaturePayload(),
	})
}

type UpdateProfileAction struct {
	UserAPIAction
}

func (a *UpdateProfileAction) RunPost(params struct{}) {
	resp, err := a.RPC().UserRPC().UpdateUserInfo(a.UserContext(), &pb.UpdateUserInfoRequest{
		UserId:   a.UserId(),
		Fullname: a.stringParam("fullname"),
		Mobile:   a.stringParam("mobile"),
		Email:    a.stringParam("email"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}
	_ = resp
	a.SuccessJSON(map[string]any{
		"updated": true,
	})
}

type UpdateLoginAction struct {
	UserAPIAction
}

func (a *UpdateLoginAction) RunPost(params struct{}) {
	resp, err := a.RPC().UserRPC().UpdateUserLogin(a.UserContext(), &pb.UpdateUserLoginRequest{
		UserId:   a.UserId(),
		Username: a.stringParam("username"),
		Password: a.stringParam("password"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}
	_ = resp
	a.SuccessJSON(map[string]any{
		"updated": true,
	})
}
