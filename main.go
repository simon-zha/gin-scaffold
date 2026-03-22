package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	_ "github.com/sirupsen/logrus"
	"project-scaffold/config"
	"project-scaffold/middlewares"
	"project-scaffold/routers"
	"project-scaffold/utils/jwtutils"
	"project-scaffold/utils/logs"
)

func main() {
	r := gin.Default()
	r.Use(middlewares.JWTMiddleWare)
	logs.Info(nil, "程序启动成功")
	if token, err := jwtutils.GetToken("simon"); err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(token)
	}
	claims, err := jwtutils.ParseToken("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InNpbW9uIiwiaXNzIjoiZG90YmFsbyIsInN1YiI6ImR1a3VhbiIsImV4cCI6MTc3NDE3OTkzNSwibmJmIjoxNzc0MTcyNzM1LCJpYXQiOjE3NzQxNzI3MzV9.2djaDcGydI7GjptcI3qC7LAeKUz2T2jqch7nOXA14hY")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(claims)
	}
	// 1. 实现全局路由注册功能，在 routers 包里面
	routers.RegisterRouters(r)
	err = r.Run(config.Port)
	if err != nil {
		return
	}

}
