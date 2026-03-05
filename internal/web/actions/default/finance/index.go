package finance

import "github.com/TeaOSLab/EdgeAdmin/internal/web/actions/actionutils"

type IndexAction struct {
	actionutils.ParentAction
}

func (this *IndexAction) Init() {
	this.Nav("finance", "finance", "finance")
}

func (this *IndexAction) RunGet(params struct{}) {
	this.Data["billingEnabled"] = this.Data["teaCommercialBilling"]
	this.Show()
}
