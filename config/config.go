package config

import (
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"project-scaffold/utils/logs"
)

const (
	TimeFormat string = "2006-01-02 15:04:05"
)

var (
	Port          string
	JWTSignKey    string
	JWTExpireTime int64 //jwt token过期时间，单位分钟
	DBUserName    string
	DBPasswd      string
)

type ReturnData struct {
	Code int                    `json:"code"`
	Msg  string                 `json:"msg"`
	Data map[string]interface{} `json:"data"`
}

func NewReturnData() ReturnData {
	returnData := ReturnData{
		Code: 200,
	}
	data := make(map[string]interface{})
	returnData.Data = data
	return returnData
}
func initLogConfig(logLevel string) {
	switch logLevel {
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "warning":
		logrus.SetLevel(logrus.WarnLevel)

	}
	logrus.SetReportCaller(true)
	logrus.SetFormatter(&logrus.JSONFormatter{TimestampFormat: TimeFormat})
}

func init() {
	logs.Debug(nil, "开始加载配置文件")
	// 设置配置默认值
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("PORT", ":8080")
	viper.SetDefault("JWT_SIGN_KEY", "dukuan")
	viper.SetDefault("JWT_EXPIRE_TIME", 120)
	// root, password
	viper.SetDefault("DB_USERNAME", "63A9F0EA7BB98050796B649E85481845")
	viper.SetDefault("DB_PASSWORD", "5F4DCC3B5AA765D61D8327DEB882CF99")
	viper.AutomaticEnv()
	// 从环境变量获取程序配置
	logLevel := viper.GetString("LOG_LEVEL")
	Port = viper.GetString("PORT")
	JWTSignKey = viper.GetString("JWT_SIGN_KEY")
	JWTExpireTime = viper.GetInt64("JWT_EXPIRE_TIME")
	DBUserName = viper.GetString("DB_USERNAME")
	DBPasswd = viper.GetString("DB_PASSWORD")
	initLogConfig(logLevel)

}
