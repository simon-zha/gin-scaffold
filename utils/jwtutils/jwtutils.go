package jwtutils

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"project-scaffold/config"
	"project-scaffold/utils/logs"
	"time"
)

var jwtSignKey = []byte(config.JWTSignKey)

// 1. 自定义声明类型
type MyCustomClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// 2. 封装成 token 的函数
// 登录的时候才调用这个函数
// 成功登录以后把 token 传回给前端
// 前端把 token 存到本地
// 之后每次请求的时候都带上这个 token
func GetToken(username string) (string, error) {
	claims := MyCustomClaims{
		username,
		jwt.RegisteredClaims{
			// A usual scenario is to set the expiration time relative to the current time
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * time.Duration(config.JWTExpireTime))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "dotbalo",
			Subject:   "dukuan",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString(jwtSignKey)
	return ss, err
}

// 3. 解析 token 进行校验
func ParseToken(ss string) (*MyCustomClaims, error) {
	token, err := jwt.ParseWithClaims(ss, &MyCustomClaims{}, func(token *jwt.Token) (any, error) {
		return jwtSignKey, nil
	})
	if err != nil {
		logs.Error(nil, "解析 token 失败")
		return nil, err
	}
	if claims, ok := token.Claims.(*MyCustomClaims); ok && token.Valid {
		return claims, nil
	} else {
		logs.Error(nil, "Token不合法")
		return nil, errors.New("Token不合法")
	}
	return nil, nil
}
