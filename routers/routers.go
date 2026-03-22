package routers

import (
	"github.com/gin-gonic/gin"
	"project-scaffold/routers/auth"
)

// 2. 注册路由的方法
func RegisterRouters(r *gin.Engine) {
	//登录的路由配置
	// 1. 登录 login
	// 2. 等出 logout, 如果 token 没存在 redis 里面是不需要实现的
	// 3. /api/auth/login
	//    /api/auth/logout
	apiGroup := r.Group("/api")
	auth.RegisterSubRouter(apiGroup)
}
