package bootstrap

import (
	"context"

	serviceConfig "aft/license/internal/config"
	sharedConfig "aft/shared/config"
	sharedDomain "aft/shared/pkg/domain"
)

type Application struct {
	Ctx    context.Context
	Cancel context.CancelFunc

	Config *sharedConfig.Config[serviceConfig.Service]

	// repository
	UserStorage    sharedDomain.UserStorage
	LicenseStorage sharedDomain.LicenseStorage

	// service
	UserService sharedDomain.UserService
}
