package instance

import (
	"github.com/scaleway/scaleway-cli/v2/core"
)

func securityGroupListDefaultRulesBuilder(c *core.Command) *core.Command {
	deprecateV1OnlyCommand(c)
	c.DeprecationMessage += " Default rules can be listed using \"scw instance security-group get <security-group-id>\"."

	return c
}

func securityGroupListRulesBuilder(c *core.Command) *core.Command {
	deprecateV1OnlyCommand(c)
	c.DeprecationMessage += " Rules can be listed using \"scw instance security-group get <security-group-id>\"."

	return c
}

func securityGroupCreateRuleBuilder(c *core.Command) *core.Command {
	deprecateV1OnlyCommand(c)
	c.DeprecationMessage += " Rules can be created using \"scw instance security-group add-rules <security-group-id ...> [arg=value ...]\"." // check usage

	return c
}

func securityGroupDeleteRuleBuilder(c *core.Command) *core.Command {
	deprecateV1OnlyCommand(c)
	c.DeprecationMessage += " Rules can be deleted using \"scw instance security-group delete-rules security-group-rule-ids.0=<security-group-rule-id>\"." // check usage

	return c
}

func securityGroupGetRuleBuilder(c *core.Command) *core.Command {
	deprecateV1OnlyCommand(c)
	c.DeprecationMessage += " Rules can be listed using \"scw instance security-group get <security-group-id>\"."

	return c
}
