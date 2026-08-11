// 由 CRUD 生成器模式维护，自定义额外接口请新增独立 registrar 文件。
package router

import (
	handler "buildadmin-go/internal/admin/handler"
	"buildadmin-go/internal/middleware"

	"github.com/gin-gonic/gin"
)

type UserLevelRegistrar struct {
	handler *handler.UserLevelHandler
}

func NewUserLevelRegistrar(handler *handler.UserLevelHandler) *UserLevelRegistrar {
	return &UserLevelRegistrar{handler: handler}
}

const userLevelRoute = "user.Level"

func (r *UserLevelRegistrar) Group() string { return "admin" }

func (r *UserLevelRegistrar) Register(g gin.IRoutes) {
	CRUDRoutes(g, userLevelRoute, r.handler)
}

func (r *UserLevelRegistrar) Capabilities() []middleware.AtomicRoute {
	return CRUDCapabilities(userLevelRoute)
}
