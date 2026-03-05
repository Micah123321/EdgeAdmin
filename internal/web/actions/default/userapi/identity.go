package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/TeaOSLab/EdgeCommon/pkg/userconfigs"
)

type IdentityAction struct {
	UserAPIAction
}

func (a *IdentityAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowIdentity(), "identity") {
		return
	}

	individualResp, err := a.RPC().UserIdentityRPC().FindEnabledUserIdentityWithOrgType(a.UserContext(), &pb.FindEnabledUserIdentityWithOrgTypeRequest{
		OrgType: userconfigs.UserIdentityOrgTypeIndividual,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	enterpriseResp, err := a.RPC().UserIdentityRPC().FindEnabledUserIdentityWithOrgType(a.UserContext(), &pb.FindEnabledUserIdentityWithOrgTypeRequest{
		OrgType: userconfigs.UserIdentityOrgTypeEnterprise,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"individual": serializeIdentity(individualResp.UserIdentity),
		"enterprise": serializeIdentity(enterpriseResp.UserIdentity),
	})
}

type CreateIdentityAction struct {
	UserAPIAction
}

func (a *CreateIdentityAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowIdentity(), "identity") {
		return
	}

	fileIds := a.int64SliceParam("fileIds")
	if len(fileIds) == 0 {
		fileIds = a.int64SliceParam("fileIdsJSON")
	}

	resp, err := a.RPC().UserIdentityRPC().CreateUserIdentity(a.UserContext(), &pb.CreateUserIdentityRequest{
		OrgType:  a.stringParam("orgType"),
		Type:     a.stringParam("type"),
		RealName: a.stringParam("realName"),
		Number:   a.stringParam("number"),
		FileIds:  fileIds,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	detailResp, err := a.RPC().UserIdentityRPC().FindEnabledUserIdentity(a.UserContext(), &pb.FindEnabledUserIdentityRequest{
		UserIdentityId: resp.UserIdentityId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"userIdentityId": resp.UserIdentityId,
		"identity":       serializeIdentity(detailResp.UserIdentity),
	})
}

type UpdateIdentityAction struct {
	UserAPIAction
}

func (a *UpdateIdentityAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowIdentity(), "identity") {
		return
	}

	fileIds := a.int64SliceParam("fileIds")
	if len(fileIds) == 0 {
		fileIds = a.int64SliceParam("fileIdsJSON")
	}

	userIdentityId := a.int64Param("userIdentityId")
	_, err := a.RPC().UserIdentityRPC().UpdateUserIdentity(a.UserContext(), &pb.UpdateUserIdentityRequest{
		UserIdentityId: userIdentityId,
		Type:           a.stringParam("type"),
		RealName:       a.stringParam("realName"),
		Number:         a.stringParam("number"),
		FileIds:        fileIds,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	detailResp, err := a.RPC().UserIdentityRPC().FindEnabledUserIdentity(a.UserContext(), &pb.FindEnabledUserIdentityRequest{
		UserIdentityId: userIdentityId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"identity": serializeIdentity(detailResp.UserIdentity),
	})
}

type SubmitIdentityAction struct {
	UserAPIAction
}

func (a *SubmitIdentityAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowIdentity(), "identity") {
		return
	}

	userIdentityId := a.int64Param("userIdentityId")
	_, err := a.RPC().UserIdentityRPC().SubmitUserIdentity(a.UserContext(), &pb.SubmitUserIdentityRequest{
		UserIdentityId: userIdentityId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"submitted": true,
	})
}

type CancelIdentityAction struct {
	UserAPIAction
}

func (a *CancelIdentityAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowIdentity(), "identity") {
		return
	}

	userIdentityId := a.int64Param("userIdentityId")
	_, err := a.RPC().UserIdentityRPC().CancelUserIdentity(a.UserContext(), &pb.CancelUserIdentityRequest{
		UserIdentityId: userIdentityId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"cancelled": true,
	})
}
