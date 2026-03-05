package helpers

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	teaconst "github.com/TeaOSLab/EdgeAdmin/internal/const"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/default/index/loginutils"
	"github.com/iwind/TeaGo/actions"
	"net/http"
)

type userAPIBaseHelper struct{}

func NewUserAPIBaseHelper() *userAPIBaseHelper {
	return &userAPIBaseHelper{}
}

func (h *userAPIBaseHelper) BeforeAction(actionPtr actions.ActionWrapper, paramName string) bool {
	return prepareUserAPIRequest(actionPtr.Object())
}

type userAPIAuth struct{}

func NewUserAPIAuth() *userAPIAuth {
	return &userAPIAuth{}
}

func (h *userAPIAuth) BeforeAction(actionPtr actions.ActionWrapper, paramName string) bool {
	action := actionPtr.Object()
	if !prepareUserAPIRequest(action) {
		return false
	}

	session, err := FindUserAPISession(action)
	if err != nil {
		WriteUserAPIError(action, http.StatusInternalServerError, err.Error())
		return false
	}
	if session == nil || session.UserId <= 0 {
		WriteUserAPIError(action, http.StatusUnauthorized, "NOT_AUTHENTICATED")
		return false
	}

	securityConfig, _ := configloaders.LoadSecurityConfig()
	if securityConfig != nil && securityConfig.CheckClientFingerprint {
		clientFingerprint := session.Values["@fingerprint"]
		if len(clientFingerprint) > 0 && clientFingerprint != loginutils.CalculateClientFingerprint(action) {
			_ = DeleteUserAPISession(action)
			WriteUserAPIError(action, http.StatusUnauthorized, "SESSION_FINGERPRINT_MISMATCH")
			return false
		}
	}

	oldClientIP := session.Values["@ip"]
	currentClientIP := loginutils.RemoteIP(action)
	if len(oldClientIP) > 0 && len(currentClientIP) > 0 && oldClientIP != currentClientIP && securityConfig != nil && securityConfig.CheckClientRegion {
		oldRegion := loginutils.LookupIPRegion(oldClientIP)
		newRegion := loginutils.LookupIPRegion(currentClientIP)
		if len(oldRegion) > 0 && len(newRegion) > 0 && oldRegion != newRegion {
			_ = DeleteUserAPISession(action)
			WriteUserAPIError(action, http.StatusUnauthorized, "SESSION_REGION_MISMATCH")
			return false
		}
	}

	action.Context.Set(teaconst.SessionUserId, session.UserId)
	action.Context.Set("userSid", session.Sid)
	return true
}

func prepareUserAPIRequest(action *actions.ActionObject) bool {
	if isEvilRequest(action.Request) {
		WriteUserAPIError(action, http.StatusForbidden, "FORBIDDEN")
		return false
	}

	if !safeFilterRequest(action.Request) {
		WriteUserAPIError(action, http.StatusForbidden, "DENIED_BY_WAF")
		return false
	}

	if teaconst.IsRecoverMode {
		WriteUserAPIError(action, http.StatusServiceUnavailable, "RECOVER_MODE")
		return false
	}

	securityConfig, _ := configloaders.LoadSecurityConfig()
	if securityConfig == nil {
		action.AddHeader("X-Frame-Options", "SAMEORIGIN")
	} else if len(securityConfig.Frame) > 0 {
		action.AddHeader("X-Frame-Options", securityConfig.Frame)
	}
	action.AddHeader("Content-Security-Policy", "default-src 'self' data:; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'")

	if !checkIP(securityConfig, loginutils.RemoteIP(action)) {
		WriteUserAPIError(action, http.StatusForbidden, "IP_NOT_ALLOWED")
		return false
	}

	if !checkRequestSecurity(securityConfig, action.Request) {
		WriteUserAPIError(action, http.StatusForbidden, "REQUEST_NOT_ALLOWED")
		return false
	}

	return true
}
