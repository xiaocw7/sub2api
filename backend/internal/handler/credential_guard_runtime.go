package handler

import (
	"xiaociwei/internal/handler/admin"
	"xiaociwei/internal/service"
)

func ProvideCredentialGuardHandler(svc *service.CredentialGuardService, totp *service.TotpService, users *service.UserService) *admin.CredentialGuardHandler {
	h := admin.NewCredentialGuardHandler(svc)
	h.SetStepUpDependencies(totp, users)
	return h
}
