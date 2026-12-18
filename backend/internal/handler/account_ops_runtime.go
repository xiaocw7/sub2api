package handler

import (
	"xiaociwei/internal/handler/admin"
	"xiaociwei/internal/service"
	subemail "xiaociwei/internal/service/email"
)

func ProvideAccountOpsHandler(svc *service.AccountOpsService, email *subemail.EmailService, totp *service.TotpService, users *service.UserService) *admin.AccountOpsHandler {
	h := admin.NewAccountOpsHandler(svc, email)
	h.SetStepUpDependencies(totp, users)
	return h
}
