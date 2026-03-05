package userapi

import (
	"encoding/json"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

func decodeJSONBytes(data []byte) any {
	if len(data) == 0 {
		return nil
	}

	var value any
	if json.Unmarshal(data, &value) == nil {
		return value
	}
	return string(data)
}

func serializeNodeCluster(cluster *pb.NodeCluster) map[string]any {
	if cluster == nil {
		return nil
	}
	return map[string]any{
		"id":   cluster.Id,
		"name": cluster.Name,
	}
}

func serializeServerGroup(group *pb.ServerGroup) map[string]any {
	if group == nil {
		return nil
	}
	return map[string]any{
		"id":     group.Id,
		"name":   group.Name,
		"userId": group.UserId,
	}
}

func serializeLogin(login *pb.Login) map[string]any {
	if login == nil {
		return nil
	}
	return map[string]any{
		"id":         login.Id,
		"type":       login.Type,
		"isOn":       login.IsOn,
		"paramsJSON": decodeJSONBytes(login.ParamsJSON),
	}
}

func serializeUserFeature(feature *pb.UserFeature) map[string]any {
	if feature == nil {
		return nil
	}
	return map[string]any{
		"code":        feature.Code,
		"name":        feature.Name,
		"description": feature.Description,
		"supportPlan": feature.SupportPlan,
	}
}

func serializeUser(user *pb.User) map[string]any {
	if user == nil {
		return nil
	}

	features := make([]map[string]any, 0, len(user.Features))
	for _, feature := range user.Features {
		features = append(features, serializeUserFeature(feature))
	}

	return map[string]any{
		"id":                     user.Id,
		"username":               user.Username,
		"fullname":               user.Fullname,
		"mobile":                 user.Mobile,
		"tel":                    user.Tel,
		"email":                  user.Email,
		"verifiedEmail":          user.VerifiedEmail,
		"verifiedMobile":         user.VerifiedMobile,
		"remark":                 user.Remark,
		"isOn":                   user.IsOn,
		"createdAt":              user.CreatedAt,
		"registeredIP":           user.RegisteredIP,
		"isVerified":             user.IsVerified,
		"isRejected":             user.IsRejected,
		"rejectReason":           user.RejectReason,
		"isDeleted":              user.IsDeleted,
		"isIndividualIdentified": user.IsIndividualIdentified,
		"isEnterpriseIdentified": user.IsEnterpriseIdentified,
		"bandwidthAlgo":          user.BandwidthAlgo,
		"lang":                   user.Lang,
		"otpLogin":               serializeLogin(user.OtpLogin),
		"nodeCluster":            serializeNodeCluster(user.NodeCluster),
		"features":               features,
	}
}

func serializeDashboard(dashboard *pb.ComposeUserDashboardResponse) map[string]any {
	if dashboard == nil {
		return nil
	}

	dailyTrafficStats := make([]map[string]any, 0, len(dashboard.DailyTrafficStats))
	for _, stat := range dashboard.DailyTrafficStats {
		dailyTrafficStats = append(dailyTrafficStats, map[string]any{
			"day":   stat.Day,
			"bytes": stat.Bytes,
		})
	}

	dailyBandwidthStats := make([]map[string]any, 0, len(dashboard.DailyPeekBandwidthStats))
	for _, stat := range dashboard.DailyPeekBandwidthStats {
		dailyBandwidthStats = append(dailyBandwidthStats, map[string]any{
			"day":   stat.Day,
			"bytes": stat.Bytes,
		})
	}

	return map[string]any{
		"countServers":              dashboard.CountServers,
		"monthlyTrafficBytes":       dashboard.MonthlyTrafficBytes,
		"monthlyPeekBandwidthBytes": dashboard.MonthlyPeekBandwidthBytes,
		"dailyTrafficBytes":         dashboard.DailyTrafficBytes,
		"dailyPeekBandwidthBytes":   dashboard.DailyPeekBandwidthBytes,
		"dailyTrafficStats":         dailyTrafficStats,
		"dailyPeekBandwidthStats":   dailyBandwidthStats,
		"bandwidthPercentile":       dashboard.BandwidthPercentile,
		"bandwidthPercentileBits":   dashboard.BandwidthPercentileBits,
	}
}

func serializeMessage(message *pb.Message) map[string]any {
	if message == nil {
		return nil
	}
	return map[string]any{
		"id":          message.Id,
		"role":        message.Role,
		"type":        message.Type,
		"body":        message.Body,
		"level":       message.Level,
		"paramsJSON":  decodeJSONBytes(message.ParamsJSON),
		"isRead":      message.IsRead,
		"createdAt":   message.CreatedAt,
		"nodeCluster": serializeNodeCluster(message.NodeCluster),
		"node": map[string]any{
			"id":   message.GetNode().GetId(),
			"name": message.GetNode().GetName(),
		},
	}
}

func serializeAccessKey(accessKey *pb.UserAccessKey) map[string]any {
	if accessKey == nil {
		return nil
	}
	return map[string]any{
		"id":          accessKey.Id,
		"userId":      accessKey.UserId,
		"subUserId":   accessKey.SubUserId,
		"isOn":        accessKey.IsOn,
		"uniqueId":    accessKey.UniqueId,
		"secret":      accessKey.Secret,
		"description": accessKey.Description,
		"accessedAt":  accessKey.AccessedAt,
	}
}

func serializeServerBrief(server *pb.Server) map[string]any {
	if server == nil {
		return nil
	}
	return map[string]any{
		"id":          server.Id,
		"name":        server.Name,
		"description": server.Description,
		"isOn":        server.IsOn,
		"type":        server.Type,
		"userPlanId":  server.UserPlanId,
		"firstDomain": server.FirstServerName,
		"createdAt":   server.CreatedAt,
	}
}

func serializeServer(server *pb.Server) map[string]any {
	if server == nil {
		return nil
	}

	serverGroups := make([]map[string]any, 0, len(server.ServerGroups))
	for _, group := range server.ServerGroups {
		serverGroups = append(serverGroups, serializeServerGroup(group))
	}

	return map[string]any{
		"id":                      server.Id,
		"isOn":                    server.IsOn,
		"type":                    server.Type,
		"name":                    server.Name,
		"description":             server.Description,
		"createdAt":               server.CreatedAt,
		"dnsName":                 server.DnsName,
		"supportCNAME":            server.SupportCNAME,
		"userPlanId":              server.UserPlanId,
		"userId":                  server.UserId,
		"countServerNames":        server.CountServerNames,
		"firstServerName":         server.FirstServerName,
		"isAuditing":              server.IsAuditing,
		"auditingAt":              server.AuditingAt,
		"auditingResult":          server.AuditingResult,
		"bandwidthTime":           server.BandwidthTime,
		"bandwidthBytes":          server.BandwidthBytes,
		"countRequests":           server.CountRequests,
		"countAttackRequests":     server.CountAttackRequests,
		"config":                  decodeJSONBytes(server.Config),
		"serverNamesJSON":         decodeJSONBytes(server.ServerNamesJSON),
		"auditingServerNamesJSON": decodeJSONBytes(server.AuditingServerNamesJSON),
		"httpJSON":                decodeJSONBytes(server.HttpJSON),
		"httpsJSON":               decodeJSONBytes(server.HttpsJSON),
		"tcpJSON":                 decodeJSONBytes(server.TcpJSON),
		"tlsJSON":                 decodeJSONBytes(server.TlsJSON),
		"udpJSON":                 decodeJSONBytes(server.UdpJSON),
		"reverseProxyJSON":        decodeJSONBytes(server.ReverseProxyJSON),
		"nodeCluster":             serializeNodeCluster(server.NodeCluster),
		"serverGroups":            serverGroups,
		"user":                    serializeUser(server.User),
	}
}

func serializePlan(plan *pb.Plan) map[string]any {
	if plan == nil {
		return nil
	}
	return map[string]any{
		"id":                          plan.Id,
		"isOn":                        plan.IsOn,
		"name":                        plan.Name,
		"description":                 plan.Description,
		"clusterId":                   plan.ClusterId,
		"hasFullFeatures":             plan.HasFullFeatures,
		"priceType":                   plan.PriceType,
		"monthlyPrice":                plan.MonthlyPrice,
		"seasonallyPrice":             plan.SeasonallyPrice,
		"yearlyPrice":                 plan.YearlyPrice,
		"totalServers":                plan.TotalServers,
		"totalServerNamesPerServer":   plan.TotalServerNamesPerServer,
		"totalServerNames":            plan.TotalServerNames,
		"dailyRequests":               plan.DailyRequests,
		"monthlyRequests":             plan.MonthlyRequests,
		"dailyWebsocketConnections":   plan.DailyWebsocketConnections,
		"monthlyWebsocketConnections": plan.MonthlyWebsocketConnections,
		"trafficLimitJSON":            decodeJSONBytes(plan.TrafficLimitJSON),
		"bandwidthLimitPerNodeJSON":   decodeJSONBytes(plan.BandwidthLimitPerNodeJSON),
		"featuresJSON":                decodeJSONBytes(plan.FeaturesJSON),
		"trafficPriceJSON":            decodeJSONBytes(plan.TrafficPriceJSON),
		"bandwidthPriceJSON":          decodeJSONBytes(plan.BandwidthPriceJSON),
		"maxUploadSizeJSON":           decodeJSONBytes(plan.MaxUploadSizeJSON),
	}
}

func serializeUserPlan(userPlan *pb.UserPlan) map[string]any {
	if userPlan == nil {
		return nil
	}

	servers := make([]map[string]any, 0, len(userPlan.Servers))
	for _, server := range userPlan.Servers {
		servers = append(servers, serializeServerBrief(server))
	}

	return map[string]any{
		"id":      userPlan.Id,
		"userId":  userPlan.UserId,
		"planId":  userPlan.PlanId,
		"isOn":    userPlan.IsOn,
		"dayTo":   userPlan.DayTo,
		"name":    userPlan.Name,
		"user":    serializeUser(userPlan.User),
		"plan":    serializePlan(userPlan.Plan),
		"servers": servers,
		"server":  serializeServerBrief(userPlan.Server),
	}
}

func serializeIdentity(identity *pb.UserIdentity) map[string]any {
	if identity == nil {
		return nil
	}
	return map[string]any{
		"id":           identity.Id,
		"type":         identity.Type,
		"realName":     identity.RealName,
		"number":       identity.Number,
		"fileIds":      identity.FileIds,
		"status":       identity.Status,
		"createdAt":    identity.CreatedAt,
		"updatedAt":    identity.UpdatedAt,
		"submittedAt":  identity.SubmittedAt,
		"rejectedAt":   identity.RejectedAt,
		"verifiedAt":   identity.VerifiedAt,
		"rejectReason": identity.RejectReason,
	}
}
