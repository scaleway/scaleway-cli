package commands

import "github.com/scaleway/scaleway-cli/v2/core"

// Apply shared annotations after assembling commands so regenerated definitions
// also get the annotations.
func markSensitiveArgs(commands *core.Commands) {
	for _, cmd := range commands.GetAll() {
		for _, spec := range cmd.ArgSpecs {
			switch spec.Name {
			case "password", "root-password", "user-password", "panel-password", "service-password",
				"db-config.password", "member.password", "new-user.password",
				"install.password", "install.service-password",
				"common-configuration.install.password", "common-configuration.install.service-password",
				"secret-key", "pairing-key", "key-material", "encrypted-key-material.data",
				"encrypted-key-material.import-token", "axfr-source.tsig-key.key",
				"runner-configuration.token", "runner-configuration.github-configuration.token",
				"runner-configuration.gitlab-configuration.token", "nats-config.credentials-file-content",
				"sqs-config.secret-access-key", "secret-environment-variables.{index}.value",
				"secret-environment-variables.{key}", "source.secret",
				"custom-certificate-chain":
				spec.Sensitive = true
			case "data":
				if cmd.Namespace == "secret" && cmd.Resource == "version" && cmd.Verb == "create" {
					spec.Sensitive = true
				}
			}
		}
	}
}
