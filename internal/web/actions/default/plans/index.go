package plans

import (
	"fmt"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/actionutils"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/iwind/TeaGo/maps"
)

type IndexAction struct {
	actionutils.ParentAction
}

func (this *IndexAction) Init() {
	this.Nav("plans", "plans", "plans")
}

func (this *IndexAction) RunGet(params struct{}) {
	countResp, err := this.RPC().PlanRPC().CountAllEnabledPlans(this.AdminContext(), &pb.CountAllEnabledPlansRequest{})
	if err != nil {
		this.ErrorPage(err)
		return
	}

	page := this.NewPage(countResp.Count)
	this.Data["page"] = page.AsHTML()

	plansResp, err := this.RPC().PlanRPC().ListEnabledPlans(this.AdminContext(), &pb.ListEnabledPlansRequest{
		Offset: page.Offset,
		Size:   page.Size,
	})
	if err != nil {
		this.ErrorPage(err)
		return
	}

	plans := make([]maps.Map, 0, len(plansResp.Plans))
	for _, plan := range plansResp.Plans {
		plans = append(plans, maps.Map{
			"id":               plan.Id,
			"name":             plan.Name,
			"description":      plan.Description,
			"isOn":             plan.IsOn,
			"clusterId":        plan.ClusterId,
			"priceType":        plan.PriceType,
			"monthlyPrice":     fmt.Sprintf("%.2f", plan.MonthlyPrice),
			"seasonalPrice":    fmt.Sprintf("%.2f", plan.SeasonallyPrice),
			"yearlyPrice":      fmt.Sprintf("%.2f", plan.YearlyPrice),
			"totalServers":     plan.TotalServers,
			"totalServerNames": plan.TotalServerNames,
		})
	}

	this.Data["plans"] = plans
	this.Show()
}
