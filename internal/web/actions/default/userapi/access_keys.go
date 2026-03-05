package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

type ListAccessKeysAction struct {
	UserAPIAction
}

func (a *ListAccessKeysAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserPortal(), "user_portal") {
		return
	}

	resp, err := a.RPC().UserAccessKeyRPC().FindAllEnabledUserAccessKeys(a.UserContext(), &pb.FindAllEnabledUserAccessKeysRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	accessKeys := make([]map[string]any, 0, len(resp.UserAccessKeys))
	for _, accessKey := range resp.UserAccessKeys {
		accessKeys = append(accessKeys, serializeAccessKey(accessKey))
	}

	a.SuccessJSON(map[string]any{
		"accessKeys": accessKeys,
	})
}

type CreateAccessKeyAction struct {
	UserAPIAction
}

func (a *CreateAccessKeyAction) RunPost(params struct{}) {
	resp, err := a.RPC().UserAccessKeyRPC().CreateUserAccessKey(a.UserContext(), &pb.CreateUserAccessKeyRequest{
		Description: a.stringParam("description"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	detailResp, err := a.RPC().UserAccessKeyRPC().FindAllEnabledUserAccessKeys(a.UserContext(), &pb.FindAllEnabledUserAccessKeysRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	var created map[string]any
	for _, accessKey := range detailResp.UserAccessKeys {
		if accessKey.Id == resp.UserAccessKeyId {
			created = serializeAccessKey(accessKey)
			break
		}
	}

	a.SuccessJSON(map[string]any{
		"userAccessKeyId": resp.UserAccessKeyId,
		"accessKey":       created,
	})
}

type UpdateAccessKeyIsOnAction struct {
	UserAPIAction
}

func (a *UpdateAccessKeyIsOnAction) RunPost(params struct{}) {
	_, err := a.RPC().UserAccessKeyRPC().UpdateUserAccessKeyIsOn(a.UserContext(), &pb.UpdateUserAccessKeyIsOnRequest{
		UserAccessKeyId: a.int64Param("userAccessKeyId"),
		IsOn:            a.boolParam("isOn"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"updated": true,
	})
}

type DeleteAccessKeyAction struct {
	UserAPIAction
}

func (a *DeleteAccessKeyAction) RunPost(params struct{}) {
	_, err := a.RPC().UserAccessKeyRPC().DeleteUserAccessKey(a.UserContext(), &pb.DeleteUserAccessKeyRequest{
		UserAccessKeyId: a.int64Param("userAccessKeyId"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"deleted": true,
	})
}
