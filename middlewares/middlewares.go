package middlewares

import (
	"github.com/gin-gonic/gin"
	"project-scaffold/config"
	"project-scaffold/utils/jwtutils"
	"project-scaffold/utils/logs"
)

func JWTMiddleWare(c *gin.Context) {
	reqestUrl := c.FullPath()
	logs.Debug(map[string]interface{}{"请求路径": reqestUrl}, "")
	if reqestUrl == "/api/auth/login" || reqestUrl == "/api/auth/logout" {
		logs.Debug(map[string]interface{}{"请求路径": reqestUrl}, "登录和退出不需要验证")
		c.Next()
		return
	}
	// 验证 token 合法性
	// 有没有携带 token
	// 先获取是否携带 token
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		returnData := config.ReturnData{
			Code: 401,
			Msg:  "请求为携带 token，请登录后尝试"}
		c.JSON(200, returnData)
		c.Abort()
		return
	}
	// token不为空的话，验证 token是否合法
	//解析前端在 HTTP 请求头（通常是 Authorization 头）中传来的 tokenString。
	//如果解析成功：err 为 nil，程序继续向下执行，说明 Token 格式合法且签名验证通过（通常还包含过期时间检查）。
	//如果解析失败：err 不为 nil（可能是 Token 过期、签名不对、格式错误等），代码进入 if 块，返回 401 状态码并调用 c.Abort() 终止后续处理。
	claims, err := jwtutils.ParseToken(tokenString)
	if err != nil {
		logs.Debug(map[string]interface{}{"token 解析失败": err.Error()}, "")
		returnData := config.ReturnData{Code: 401, Msg: "token校验失败"}
		c.JSON(200, returnData)
		c.Abort()
		return
	}
	// 验证成功
	// c.Set 是将数据存储在当前这次 HTTP 请求的上下文内存中。
	c.Set("claims", claims)
	c.Next()

}
