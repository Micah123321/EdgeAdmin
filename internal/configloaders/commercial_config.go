package configloaders

import (
	"encoding/json"
	"github.com/TeaOSLab/EdgeAdmin/internal/rpc"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/TeaOSLab/EdgeCommon/pkg/systemconfigs"
	"reflect"
)

var sharedCommercialConfig *systemconfigs.CommercialConfig

func LoadCommercialConfig() (*systemconfigs.CommercialConfig, error) {
	locker.Lock()
	defer locker.Unlock()

	config, err := loadCommercialConfig()
	if err != nil {
		return nil, err
	}

	v := reflect.Indirect(reflect.ValueOf(config)).Interface().(systemconfigs.CommercialConfig)
	return &v, nil
}

func ReloadCommercialConfig() error {
	locker.Lock()
	defer locker.Unlock()

	sharedCommercialConfig = nil
	_, err := loadCommercialConfig()
	return err
}

func FeatureEnabled(code string) bool {
	config, _ := LoadCommercialConfig()
	return config != nil && config.FeatureEnabled(code)
}

func ShowUserPortal() bool {
	return FeatureEnabled(systemconfigs.CommercialFeatureUserPortal)
}

func ShowRegistration() bool {
	return FeatureEnabled(systemconfigs.CommercialFeatureRegistration)
}

func ShowUserServiceManagement() bool {
	return FeatureEnabled(systemconfigs.CommercialFeatureUserServiceManagement)
}

func ShowPlans() bool {
	return FeatureEnabled(systemconfigs.CommercialFeaturePlans)
}

func ShowBilling() bool {
	return FeatureEnabled(systemconfigs.CommercialFeatureBilling)
}

func ShowIdentity() bool {
	return FeatureEnabled(systemconfigs.CommercialFeatureIdentity)
}

func ShowMessages() bool {
	return FeatureEnabled(systemconfigs.CommercialFeatureMessages)
}

func ShowAdvancedRuntime() bool {
	return FeatureEnabled(systemconfigs.CommercialFeatureAdvancedRuntime)
}

func MaxNodes() int32 {
	config, _ := LoadCommercialConfig()
	if config == nil {
		return 0
	}
	return config.MaxNodes
}

func loadCommercialConfig() (*systemconfigs.CommercialConfig, error) {
	if sharedCommercialConfig != nil {
		return sharedCommercialConfig, nil
	}

	rpcClient, err := rpc.SharedRPC()
	if err != nil {
		return nil, err
	}
	resp, err := rpcClient.SysSettingRPC().ReadSysSetting(rpcClient.Context(0), &pb.ReadSysSettingRequest{
		Code: systemconfigs.SettingCodeCommercialConfig,
	})
	if err != nil {
		return nil, err
	}

	config := systemconfigs.DefaultCommercialConfig()
	if len(resp.ValueJSON) > 0 {
		err = json.Unmarshal(resp.ValueJSON, config)
		if err != nil {
			return nil, err
		}
	}
	sharedCommercialConfig = config.Normalize()
	return sharedCommercialConfig, nil
}
