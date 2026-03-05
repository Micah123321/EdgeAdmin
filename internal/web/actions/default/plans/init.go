package plans

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/helpers"
	"github.com/iwind/TeaGo"
)

func init() {
	TeaGo.BeforeStart(func(server *TeaGo.Server) {
		server.
			Helper(helpers.NewUserMustAuth(configloaders.AdminModuleCodePlan)).
			Prefix("/plans").
			Data("teaMenu", "plans").
			Data("teaSubMenu", "plans").
			Get("", new(IndexAction)).
			EndAll()
	})
}
