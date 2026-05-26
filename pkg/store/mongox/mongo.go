package mongox

import (
	"go.mongodb.org/mongo-driver/mongo"
)

/*
DB: 返回name定义的mysql DB handler
name: 唯一名称
opts: Open Option, 用于覆盖配置文件中定义的配置
example: DB := DB("StdConfig", orm.RawConfig(constant.ConfigKey("mongodb.StdConfig"))
*/

func newSession(config *Config) *mongo.Client {
	_ = "STUB: not implemented"

	// check config param
	return nil
}

func isConfigErr(config *Config) { _ = "STUB: not implemented"; return }
