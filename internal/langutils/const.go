package langutils

// PHP魔术方法列表
var phpMagicMethods = map[string]bool{
	"__construct":  true,
	"__destruct":   true,
	"__call":       true,
	"__callStatic": true,
	"__get":        true,
	"__set":        true,
	"__isset":      true,
	"__unset":      true,
	"__sleep":      true,
	"__wakeup":     true,
	"__toString":   true,
	"__invoke":     true,
	"__set_state":  true,
	"__clone":      true,
	"__debugInfo":  true,
}
