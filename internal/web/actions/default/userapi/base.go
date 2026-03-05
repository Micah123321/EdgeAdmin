package userapi

import (
	"context"
	"encoding/json"
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	teaconst "github.com/TeaOSLab/EdgeAdmin/internal/const"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/actionutils"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/helpers"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

var userAPIListSplitter = regexp.MustCompile(`[\r\n,]+`)

type UserAPIAction struct {
	actionutils.ParentAction

	requestLoaded bool
	requestJSON   map[string]any
	userCtx       context.Context
	systemCtx     context.Context
}

func (a *UserAPIAction) UserId() int64 {
	return a.Context.GetInt64(teaconst.SessionUserId)
}

func (a *UserAPIAction) UserContext() context.Context {
	if a.userCtx != nil {
		return a.userCtx
	}
	a.userCtx = a.RPC().UserContext(a.UserId())
	return a.userCtx
}

func (a *UserAPIAction) SystemContext() context.Context {
	if a.systemCtx != nil {
		return a.systemCtx
	}
	a.systemCtx = a.RPC().Context(0)
	return a.systemCtx
}

func (a *UserAPIAction) SuccessJSON(data any) {
	helpers.WriteUserAPIData(&a.ActionObject, http.StatusOK, data)
}

func (a *UserAPIAction) FailJSON(status int, message string) {
	helpers.WriteUserAPIError(&a.ActionObject, status, message)
}

func (a *UserAPIAction) ErrorJSON(err error) {
	if err == nil {
		a.FailJSON(http.StatusInternalServerError, "UNKNOWN_ERROR")
		return
	}
	a.FailJSON(http.StatusInternalServerError, err.Error())
}

func (a *UserAPIAction) RequireFeature(enabled bool, code string) bool {
	if enabled {
		return true
	}
	a.FailJSON(http.StatusNotFound, "FEATURE_DISABLED:"+code)
	return false
}

func (a *UserAPIAction) FeaturePayload() map[string]any {
	return map[string]any{
		"userPortal":            configloaders.ShowUserPortal(),
		"registration":          configloaders.ShowRegistration(),
		"userServiceManagement": configloaders.ShowUserServiceManagement(),
		"plans":                 configloaders.ShowPlans(),
		"billing":               configloaders.ShowBilling(),
		"identity":              configloaders.ShowIdentity(),
		"messages":              configloaders.ShowMessages(),
		"advancedRuntime":       configloaders.ShowAdvancedRuntime(),
		"maxNodes":              configloaders.MaxNodes(),
	}
}

func (a *UserAPIAction) requestValue(key string) any {
	if v, ok := a.loadRequestJSON()[key]; ok {
		return v
	}

	_ = a.Request.ParseForm()
	if a.Request.Form != nil {
		if values, ok := a.Request.Form[key]; ok {
			if len(values) == 1 {
				return values[0]
			}
			if len(values) > 1 {
				result := make([]string, 0, len(values))
				for _, value := range values {
					if len(value) > 0 {
						result = append(result, value)
					}
				}
				return result
			}
		}
	}

	queryValues := a.Request.URL.Query()[key]
	if len(queryValues) == 1 {
		return queryValues[0]
	}
	if len(queryValues) > 1 {
		return queryValues
	}

	return nil
}

func (a *UserAPIAction) loadRequestJSON() map[string]any {
	if a.requestLoaded {
		return a.requestJSON
	}

	a.requestLoaded = true
	a.requestJSON = map[string]any{}

	contentType := strings.ToLower(a.Request.Header.Get("Content-Type"))
	if !strings.Contains(contentType, "application/json") {
		return a.requestJSON
	}

	body, err := io.ReadAll(a.Request.Body)
	if err != nil || len(body) == 0 {
		return a.requestJSON
	}

	_ = json.Unmarshal(body, &a.requestJSON)
	return a.requestJSON
}

func (a *UserAPIAction) stringParam(key string) string {
	raw := a.requestValue(key)
	switch value := raw.(type) {
	case string:
		return strings.TrimSpace(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case int64:
		return strconv.FormatInt(value, 10)
	case int:
		return strconv.Itoa(value)
	case bool:
		if value {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

func (a *UserAPIAction) int64Param(key string) int64 {
	raw := a.requestValue(key)
	switch value := raw.(type) {
	case float64:
		return int64(value)
	case float32:
		return int64(value)
	case int64:
		return value
	case int32:
		return int64(value)
	case int:
		return int64(value)
	case string:
		result, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		return result
	default:
		return 0
	}
}

func (a *UserAPIAction) int32Param(key string) int32 {
	return int32(a.int64Param(key))
}

func (a *UserAPIAction) boolParam(key string) bool {
	raw := a.requestValue(key)
	switch value := raw.(type) {
	case bool:
		return value
	case float64:
		return value > 0
	case int64:
		return value > 0
	case int:
		return value > 0
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "yes", "on":
			return true
		default:
			return false
		}
	default:
		return false
	}
}

func (a *UserAPIAction) stringSliceParam(key string) []string {
	raw := a.requestValue(key)
	return normalizeStringSlice(raw)
}

func (a *UserAPIAction) int64SliceParam(key string) []int64 {
	raw := a.requestValue(key)
	switch value := raw.(type) {
	case []any:
		result := make([]int64, 0, len(value))
		for _, item := range value {
			result = append(result, normalizeInt64Slice(item)...)
		}
		return result
	default:
		return normalizeInt64Slice(value)
	}
}

func normalizeStringSlice(raw any) []string {
	switch value := raw.(type) {
	case []string:
		result := make([]string, 0, len(value))
		for _, item := range value {
			item = strings.TrimSpace(item)
			if len(item) > 0 {
				result = append(result, item)
			}
		}
		return result
	case []any:
		result := make([]string, 0, len(value))
		for _, item := range value {
			if itemString, ok := item.(string); ok {
				itemString = strings.TrimSpace(itemString)
				if len(itemString) > 0 {
					result = append(result, itemString)
				}
			}
		}
		return result
	case string:
		value = strings.TrimSpace(value)
		if len(value) == 0 {
			return nil
		}

		if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
			var items []string
			if json.Unmarshal([]byte(value), &items) == nil {
				return normalizeStringSlice(items)
			}
		}

		parts := userAPIListSplitter.Split(value, -1)
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if len(part) > 0 {
				result = append(result, part)
			}
		}
		return result
	default:
		return nil
	}
}

func normalizeInt64Slice(raw any) []int64 {
	switch value := raw.(type) {
	case []int64:
		return value
	case []string:
		result := make([]int64, 0, len(value))
		for _, item := range value {
			number, _ := strconv.ParseInt(strings.TrimSpace(item), 10, 64)
			if number > 0 {
				result = append(result, number)
			}
		}
		return result
	case []any:
		result := make([]int64, 0, len(value))
		for _, item := range value {
			result = append(result, normalizeInt64Slice(item)...)
		}
		return result
	case float64:
		if value > 0 {
			return []int64{int64(value)}
		}
	case int64:
		if value > 0 {
			return []int64{value}
		}
	case int:
		if value > 0 {
			return []int64{int64(value)}
		}
	case string:
		value = strings.TrimSpace(value)
		if len(value) == 0 {
			return nil
		}

		if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
			var items []int64
			if json.Unmarshal([]byte(value), &items) == nil {
				return items
			}

			var stringItems []string
			if json.Unmarshal([]byte(value), &stringItems) == nil {
				return normalizeInt64Slice(stringItems)
			}
		}

		parts := userAPIListSplitter.Split(value, -1)
		result := make([]int64, 0, len(parts))
		for _, part := range parts {
			number, _ := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if number > 0 {
				result = append(result, number)
			}
		}
		return result
	}

	return nil
}
