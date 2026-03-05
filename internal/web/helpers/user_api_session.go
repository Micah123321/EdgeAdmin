package helpers

import (
	"encoding/json"
	teaconst "github.com/TeaOSLab/EdgeAdmin/internal/const"
	"github.com/TeaOSLab/EdgeAdmin/internal/rpc"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/default/index/loginutils"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/iwind/TeaGo/actions"
	"github.com/iwind/TeaGo/rands"
	"net/http"
	"strconv"
)

type UserAPISession struct {
	Sid          string
	UserId       int64
	Values       map[string]string
	LoginSession *pb.LoginSession
}

func SetUserAPICookie(action *actions.ActionObject, sid string, remember bool) {
	maxAge := 0
	if remember {
		maxAge = 14 * 86400
	}

	cookie := &http.Cookie{
		Name:     teaconst.CookieUserSID,
		Value:    sid,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
	}
	if action.Request.TLS != nil {
		cookie.SameSite = http.SameSiteStrictMode
		cookie.Secure = true
	}
	action.AddCookie(cookie)
}

func UnsetUserAPICookie(action *actions.ActionObject) {
	cookie := &http.Cookie{
		Name:     teaconst.CookieUserSID,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	}
	if action.Request.TLS != nil {
		cookie.SameSite = http.SameSiteStrictMode
		cookie.Secure = true
	}
	action.AddCookie(cookie)
}

func FindUserAPISID(action *actions.ActionObject) string {
	cookie, err := action.Request.Cookie(teaconst.CookieUserSID)
	if err != nil || cookie == nil {
		return ""
	}
	return cookie.Value
}

func FindUserAPISession(action *actions.ActionObject) (*UserAPISession, error) {
	sid := FindUserAPISID(action)
	if len(sid) == 0 {
		return nil, nil
	}

	rpcClient, err := rpc.SharedRPC()
	if err != nil {
		return nil, err
	}

	resp, err := rpcClient.LoginSessionRPC().FindLoginSession(rpcClient.Context(0), &pb.FindLoginSessionRequest{
		Sid: sid,
	})
	if err != nil {
		return nil, err
	}
	if resp.LoginSession == nil || resp.LoginSession.UserId <= 0 {
		return nil, nil
	}

	values := map[string]string{}
	if len(resp.LoginSession.ValuesJSON) > 0 {
		_ = json.Unmarshal(resp.LoginSession.ValuesJSON, &values)
	}

	return &UserAPISession{
		Sid:          sid,
		UserId:       resp.LoginSession.UserId,
		Values:       values,
		LoginSession: resp.LoginSession,
	}, nil
}

func CreateUserAPISession(action *actions.ActionObject, userId int64, remember bool) (*UserAPISession, error) {
	rpcClient, err := rpc.SharedRPC()
	if err != nil {
		return nil, err
	}

	sid := rands.HexString(32)
	localSID := rands.HexString(32)
	fingerprint := loginutils.CalculateClientFingerprint(action)
	clientIP := loginutils.RemoteIP(action)

	for key, value := range map[string]string{
		teaconst.SessionUserId: userIDString(userId),
		"@fingerprint":         fingerprint,
		"@ip":                  clientIP,
		"@localSid":            localSID,
	} {
		_, err = rpcClient.LoginSessionRPC().WriteLoginSessionValue(rpcClient.Context(0), &pb.WriteLoginSessionValueRequest{
			Sid:   sid,
			Key:   key,
			Value: value,
		})
		if err != nil {
			return nil, err
		}
	}

	_, err = rpcClient.LoginSessionRPC().ClearOldLoginSessions(rpcClient.Context(0), &pb.ClearOldLoginSessionsRequest{
		Sid: sid,
		Ip:  clientIP,
	})
	if err != nil {
		return nil, err
	}

	SetUserAPICookie(action, sid, remember)

	return &UserAPISession{
		Sid:    sid,
		UserId: userId,
		Values: map[string]string{
			teaconst.SessionUserId: userIDString(userId),
			"@fingerprint":         fingerprint,
			"@ip":                  clientIP,
			"@localSid":            localSID,
		},
	}, nil
}

func DeleteUserAPISession(action *actions.ActionObject) error {
	sid := FindUserAPISID(action)
	UnsetUserAPICookie(action)
	if len(sid) == 0 {
		return nil
	}

	rpcClient, err := rpc.SharedRPC()
	if err != nil {
		return err
	}
	_, err = rpcClient.LoginSessionRPC().DeleteLoginSession(rpcClient.Context(0), &pb.DeleteLoginSessionRequest{
		Sid: sid,
	})
	return err
}

func userIDString(userId int64) string {
	return strconv.FormatInt(userId, 10)
}
