package finance

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/helpers"
	"github.com/iwind/TeaGo"
)

func init() {
	TeaGo.BeforeStart(func(server *TeaGo.Server) {
		server.
			Helper(helpers.NewUserMustAuth(configloaders.AdminModuleCodeFinance)).
			Prefix("/finance").
			Data("teaMenu", "finance").
			Data("teaSubMenu", "finance").
			Get("", new(IndexAction)).
			EndAll()
	})
}
