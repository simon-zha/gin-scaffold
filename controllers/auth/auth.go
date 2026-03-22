package auth

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"project-scaffold/config"
	"project-scaffold/utils/jwtutils"
	"project-scaffold/utils/logs"
)

type UserInfo struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(c *gin.Context) {
	// 1. 获取前端传过来的用户名和密码
	userInfo := UserInfo{}
	if err := c.ShouldBindJSON(&userInfo); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"msg":    err.Error(),
			"status": 401,
		})
		return
	}
	logs.Debug(map[string]interface{}{"用户名": userInfo.Username, "密码": userInfo.Password}, "开始验证登录信息")
	// 如果用户名和密码都正确的话，就生成 JWT token
	if userInfo.Username == config.DBUserName && userInfo.Password == config.DBPasswd {
		token, err := jwtutils.GetToken(userInfo.Username)
		if err != nil {
			logs.Error(map[string]interface{}{"用户名": userInfo.Username, "密码": userInfo.Password, "错误信息": err.Error()}, "用户名密码正确 token 生成失败")
			returnData := config.ReturnData{Code: 401, Msg: "生成 token 失败"}
			c.JSON(200, returnData)
			return
		}
		logs.Info(map[string]interface{}{"用户名": userInfo.Username, "密码": userInfo.Password}, "生成token成功")
		data := make(map[string]interface{})
		data["token"] = token
		returnData := config.ReturnData{Msg: "登录成功", Data: data}
		c.JSON(200, returnData)
		return
	} else {
		// 用户名和密码错误
		returnData := config.ReturnData{Msg: "用户名或密码错误", Code: 401}
		c.JSON(200, returnData)
		return
	}

}

func Logout(c *gin.Context) {
	returnData := config.ReturnData{Msg: "用户登出成功"}
	c.JSON(http.StatusOK, returnData)
	logs.Debug(map[string]interface{}{}, "登出成功")
}
