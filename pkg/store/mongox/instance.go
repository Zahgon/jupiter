package mongox

import (
	"sync"

	"go.mongodb.org/mongo-driver/mongo"
)

var _instances = sync.Map{}

// Range 遍历所有实例
func Range(fn func(name string, db *mongo.Client) bool) { _ = "STUB: not implemented"; return }

// Get ...
func Get(name string) *mongo.Client { _ = "STUB: not implemented"; return nil }
