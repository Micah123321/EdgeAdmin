package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/web/helpers"
	"github.com/iwind/TeaGo"
)

func init() {
	TeaGo.BeforeStart(func(server *TeaGo.Server) {
		server.
			Helper(helpers.NewUserAPIBaseHelper()).
			Prefix("/user-api").
			Get("/features", new(FeaturesAction)).
			Post("/auth/login", new(LoginAction)).
			Post("/auth/register", new(RegisterAction)).
			EndAll()

		server.
			Helper(helpers.NewUserAPIAuth()).
			Prefix("/user-api").
			Post("/auth/logout", new(LogoutAction)).
			Get("/me", new(MeAction)).
			Post("/me/update-profile", new(UpdateProfileAction)).
			Post("/me/update-login", new(UpdateLoginAction)).
			Get("/messages", new(ListMessagesAction)).
			Post("/messages/read", new(ReadMessagesAction)).
			Post("/messages/read-all", new(ReadAllMessagesAction)).
			Get("/access-keys", new(ListAccessKeysAction)).
			Post("/access-keys/create", new(CreateAccessKeyAction)).
			Post("/access-keys/update-is-on", new(UpdateAccessKeyIsOnAction)).
			Post("/access-keys/delete", new(DeleteAccessKeyAction)).
			Get("/servers", new(ListServersAction)).
			Get("/servers/basic", new(ServerBasicAction)).
			Post("/servers/create", new(CreateServerAction)).
			Post("/servers/update-basic", new(UpdateServerBasicAction)).
			Post("/servers/update-is-on", new(UpdateServerIsOnAction)).
			Post("/servers/delete", new(DeleteServerAction)).
			Get("/server-plans", new(ServerPlansAction)).
			Post("/server-plans/update", new(UpdateServerPlanAction)).
			Get("/plans", new(ListPlansAction)).
			Post("/plans/buy", new(BuyPlanAction)).
			Post("/plans/renew", new(RenewPlanAction)).
			Get("/billing", new(BillingAction)).
			Get("/identity", new(IdentityAction)).
			Post("/identity/create", new(CreateIdentityAction)).
			Post("/identity/update", new(UpdateIdentityAction)).
			Post("/identity/submit", new(SubmitIdentityAction)).
			Post("/identity/cancel", new(CancelIdentityAction)).
			EndAll()
	})
}
