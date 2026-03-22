package logs

import "github.com/sirupsen/logrus"

// 打印 debug 类型的日志
// logrus 里面常用的就是withFileds,而 withFileds本身就是 map 类型
// 所以我们的 debug 函数的形参就初始化一个 map，value的类型不确定所以用 interface或者 any
func Debug(fileds map[string]interface{}, msg string) {
	logrus.WithFields(fileds).Debug(msg)
}

func Info(fileds map[string]interface{}, msg string) {
	logrus.WithFields(fileds).Info(msg)
}

func Error(fileds map[string]interface{}, msg string) {
	logrus.WithFields(fileds).Error(msg)
}

func Warning(fileds map[string]interface{}, msg string) {
	logrus.WithFields(fileds).Warning(msg)
}
