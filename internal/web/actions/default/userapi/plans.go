package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

type ListPlansAction struct {
	UserAPIAction
}

func (a *ListPlansAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowPlans(), "plans") {
		return
	}

	plansResp, err := a.RPC().PlanRPC().FindAllAvailablePlans(a.SystemContext(), &pb.FindAllAvailablePlansRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	userPlansResp, err := a.RPC().UserPlanRPC().ListEnabledUserPlans(a.UserContext(), &pb.ListEnabledUserPlansRequest{
		Offset: 0,
		Size:   100,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	plans := make([]map[string]any, 0, len(plansResp.Plans))
	for _, plan := range plansResp.Plans {
		plans = append(plans, serializePlan(plan))
	}

	userPlans := make([]map[string]any, 0, len(userPlansResp.UserPlans))
	for _, userPlan := range userPlansResp.UserPlans {
		userPlans = append(userPlans, serializeUserPlan(userPlan))
	}

	a.SuccessJSON(map[string]any{
		"plans":     plans,
		"userPlans": userPlans,
	})
}

type BuyPlanAction struct {
	UserAPIAction
}

func (a *BuyPlanAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowPlans(), "plans") {
		return
	}

	resp, err := a.RPC().UserPlanRPC().BuyUserPlan(a.UserContext(), &pb.BuyUserPlanRequest{
		PlanId:      a.int64Param("planId"),
		DayTo:       a.stringParam("dayTo"),
		Period:      a.stringParam("period"),
		CountPeriod: a.int32Param("countPeriod"),
		Name:        a.stringParam("name"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	detailResp, err := a.RPC().UserPlanRPC().FindEnabledUserPlan(a.UserContext(), &pb.FindEnabledUserPlanRequest{
		UserPlanId: resp.UserPlanId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"userPlanId": resp.UserPlanId,
		"userPlan":   serializeUserPlan(detailResp.UserPlan),
	})
}

type RenewPlanAction struct {
	UserAPIAction
}

func (a *RenewPlanAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowPlans(), "plans") {
		return
	}

	userPlanId := a.int64Param("userPlanId")
	_, err := a.RPC().UserPlanRPC().RenewUserPlan(a.UserContext(), &pb.RenewUserPlanRequest{
		UserPlanId:  userPlanId,
		DayTo:       a.stringParam("dayTo"),
		Period:      a.stringParam("period"),
		CountPeriod: a.int32Param("countPeriod"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	detailResp, err := a.RPC().UserPlanRPC().FindEnabledUserPlan(a.UserContext(), &pb.FindEnabledUserPlanRequest{
		UserPlanId: userPlanId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"userPlan": serializeUserPlan(detailResp.UserPlan),
	})
}
