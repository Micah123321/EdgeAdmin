package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

type ListServersAction struct {
	UserAPIAction
}

func (a *ListServersAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserServiceManagement(), "user_service_management") {
		return
	}

	size := a.int64Param("size")
	if size <= 0 {
		size = 20
	}

	resp, err := a.RPC().ServerRPC().ListEnabledServersMatch(a.UserContext(), &pb.ListEnabledServersMatchRequest{
		Offset:             a.int64Param("offset"),
		Size:               size,
		ServerGroupId:      a.int64Param("serverGroupId"),
		Keyword:            a.stringParam("keyword"),
		AuditingFlag:       a.int32Param("auditingFlag"),
		ProtocolFamily:     a.stringParam("protocolFamily"),
		TrafficOutAsc:      a.boolParam("trafficOutAsc"),
		TrafficOutDesc:     a.boolParam("trafficOutDesc"),
		RequestsAsc:        a.boolParam("requestsAsc"),
		RequestsDesc:       a.boolParam("requestsDesc"),
		AttackRequestsAsc:  a.boolParam("attackRequestsAsc"),
		AttackRequestsDesc: a.boolParam("attackRequestsDesc"),
		IgnoreServerNames:  a.boolParam("ignoreServerNames"),
		IgnoreSSLCerts:     a.boolParam("ignoreSSLCerts"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	servers := make([]map[string]any, 0, len(resp.Servers))
	for _, server := range resp.Servers {
		servers = append(servers, serializeServer(server))
	}

	a.SuccessJSON(map[string]any{
		"servers": servers,
	})
}

type ServerBasicAction struct {
	UserAPIAction
}

func (a *ServerBasicAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserServiceManagement(), "user_service_management") {
		return
	}

	resp, err := a.RPC().ServerRPC().FindEnabledUserServerBasic(a.UserContext(), &pb.FindEnabledUserServerBasicRequest{
		ServerId: a.int64Param("serverId"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"server": serializeServer(resp.Server),
	})
}

type CreateServerAction struct {
	UserAPIAction
}

func (a *CreateServerAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserServiceManagement(), "user_service_management") {
		return
	}

	domains := a.stringSliceParam("domains")
	if len(domains) == 0 {
		domains = a.stringSliceParam("domainsJSON")
	}
	originAddrs := a.stringSliceParam("originAddrs")
	if len(originAddrs) == 0 {
		originAddrs = a.stringSliceParam("originAddrsJSON")
	}
	sslCertIds := a.int64SliceParam("sslCertIds")
	if len(sslCertIds) == 0 {
		sslCertIds = a.int64SliceParam("sslCertIdsJSON")
	}

	createResp, err := a.RPC().ServerRPC().CreateBasicHTTPServer(a.UserContext(), &pb.CreateBasicHTTPServerRequest{
		Domains:         domains,
		SslCertIds:      sslCertIds,
		OriginAddrs:     originAddrs,
		EnableWebsocket: a.boolParam("enableWebsocket"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	userPlanId := a.int64Param("userPlanId")
	if userPlanId > 0 {
		_, err = a.RPC().ServerRPC().UpdateServerUserPlan(a.UserContext(), &pb.UpdateServerUserPlanRequest{
			ServerId:   createResp.ServerId,
			UserPlanId: userPlanId,
		})
		if err != nil {
			a.ErrorJSON(err)
			return
		}
	}

	basicResp, err := a.RPC().ServerRPC().FindEnabledUserServerBasic(a.UserContext(), &pb.FindEnabledUserServerBasicRequest{
		ServerId: createResp.ServerId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"serverId": createResp.ServerId,
		"server":   serializeServer(basicResp.Server),
	})
}

type UpdateServerBasicAction struct {
	UserAPIAction
}

func (a *UpdateServerBasicAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserServiceManagement(), "user_service_management") {
		return
	}

	_, err := a.RPC().ServerRPC().UpdateEnabledUserServerBasic(a.UserContext(), &pb.UpdateEnabledUserServerBasicRequest{
		ServerId: a.int64Param("serverId"),
		Name:     a.stringParam("name"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"updated": true,
	})
}

type UpdateServerIsOnAction struct {
	UserAPIAction
}

func (a *UpdateServerIsOnAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserServiceManagement(), "user_service_management") {
		return
	}

	_, err := a.RPC().ServerRPC().UpdateServerIsOn(a.UserContext(), &pb.UpdateServerIsOnRequest{
		ServerId: a.int64Param("serverId"),
		IsOn:     a.boolParam("isOn"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"updated": true,
	})
}

type DeleteServerAction struct {
	UserAPIAction
}

func (a *DeleteServerAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowUserServiceManagement(), "user_service_management") {
		return
	}

	_, err := a.RPC().ServerRPC().DeleteServer(a.UserContext(), &pb.DeleteServerRequest{
		ServerId: a.int64Param("serverId"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"deleted": true,
	})
}

type ServerPlansAction struct {
	UserAPIAction
}

func (a *ServerPlansAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowPlans(), "plans") {
		return
	}

	serverId := a.int64Param("serverId")
	currentResp, err := a.RPC().ServerRPC().FindServerUserPlan(a.UserContext(), &pb.FindServerUserPlanRequest{
		ServerId: serverId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	listResp, err := a.RPC().UserPlanRPC().FindAllEnabledUserPlansForServer(a.UserContext(), &pb.FindAllEnabledUserPlansForServerRequest{
		ServerId: serverId,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	userPlans := make([]map[string]any, 0, len(listResp.UserPlans))
	for _, userPlan := range listResp.UserPlans {
		userPlans = append(userPlans, serializeUserPlan(userPlan))
	}

	a.SuccessJSON(map[string]any{
		"userPlan":  serializeUserPlan(currentResp.UserPlan),
		"userPlans": userPlans,
	})
}

type UpdateServerPlanAction struct {
	UserAPIAction
}

func (a *UpdateServerPlanAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowPlans(), "plans") {
		return
	}

	_, err := a.RPC().ServerRPC().UpdateServerUserPlan(a.UserContext(), &pb.UpdateServerUserPlanRequest{
		ServerId:   a.int64Param("serverId"),
		UserPlanId: a.int64Param("userPlanId"),
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"updated": true,
	})
}
