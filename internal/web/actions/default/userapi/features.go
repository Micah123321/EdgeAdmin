package userapi

type FeaturesAction struct {
	UserAPIAction
}

func (a *FeaturesAction) RunGet(params struct{}) {
	a.SuccessJSON(a.FeaturePayload())
}
