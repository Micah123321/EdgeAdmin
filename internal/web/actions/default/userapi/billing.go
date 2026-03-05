package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

type BillingAction struct {
	UserAPIAction
}

func (a *BillingAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowBilling(), "billing") {
		return
	}

	priceResp, err := a.RPC().UserRPC().FindUserPriceInfo(a.UserContext(), &pb.FindUserPriceInfoRequest{})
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

	userPlans := make([]map[string]any, 0, len(userPlansResp.UserPlans))
	for _, userPlan := range userPlansResp.UserPlans {
		userPlans = append(userPlans, serializeUserPlan(userPlan))
	}

	result := map[string]any{
		"priceType":   priceResp.PriceType,
		"pricePeriod": priceResp.PricePeriod,
		"userPlans":   userPlans,
	}

	if configloaders.ShowPlans() {
		plansResp, err := a.RPC().PlanRPC().FindAllAvailablePlans(a.SystemContext(), &pb.FindAllAvailablePlansRequest{})
		if err != nil {
			a.ErrorJSON(err)
			return
		}

		plans := make([]map[string]any, 0, len(plansResp.Plans))
		for _, plan := range plansResp.Plans {
			plans = append(plans, serializePlan(plan))
		}
		result["plans"] = plans
	}

	a.SuccessJSON(result)
}
