package rdb

import (
	"fmt"

	"github.com/scaleway/scaleway-cli/v2/core"
)

const rdbPasswordPlaceholder = "YOUR_PASSWORD"

type ConfigType string

const (
	ConfigTypePHP        ConfigType = "php"
	ConfigTypeNode       ConfigType = "node"
	ConfigTypeTypeScript ConfigType = "typescript"
	ConfigTypePython     ConfigType = "python"
	ConfigTypeGo         ConfigType = "go"
	ConfigTypeRust       ConfigType = "rust"
)

func renderRDBConfig(configType ConfigType, info *ConnectionInfo) (core.RawResult, error) {
	switch configType {
	case ConfigTypePHP,
		ConfigTypeNode,
		ConfigTypeTypeScript,
		ConfigTypePython,
		ConfigTypeGo,
		ConfigTypeRust:
		return RenderConfigTemplate(configType, info)
	default:
		return core.RawResult(""), fmt.Errorf("unsupported config type %q", configType)
	}
}
