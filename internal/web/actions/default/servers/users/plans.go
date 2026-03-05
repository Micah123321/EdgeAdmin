// Copyright 2021 GoEdge CDN goedge.cdn@gmail.com. All rights reserved.
//go:build !plus

package users

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/actionutils"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/iwind/TeaGo/maps"
)

type PlansAction struct {
	actionutils.ParentAction
}

func (this *PlansAction) RunPost(params struct {
	UserId   int64
	ServerId int64
}) {
	resp, err := this.RPC().UserPlanRPC().FindAllEnabledUserPlansForServer(this.AdminContext(), &pb.FindAllEnabledUserPlansForServerRequest{
		UserId:   params.UserId,
		ServerId: params.ServerId,
	})
	if err != nil {
		this.ErrorPage(err)
		return
	}

	plans := make([]maps.Map, 0, len(resp.UserPlans))
	for _, userPlan := range resp.UserPlans {
		planMap := maps.Map{
			"id":    userPlan.Id,
			"name":  userPlan.Name,
			"dayTo": userPlan.DayTo,
		}
		if userPlan.Plan != nil {
			planMap["planId"] = userPlan.Plan.Id
			planMap["planName"] = userPlan.Plan.Name
			planMap["priceType"] = userPlan.Plan.PriceType
		}
		plans = append(plans, planMap)
	}

	this.Data["plans"] = plans
	this.Success()
}
