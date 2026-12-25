package cmd

import (
	"github.com/alexfalkowski/go-service/v4/cli"
	"github.com/alexfalkowski/go-service/v4/strings"
)

// RegisterServer for cmd.
func RegisterServer(command cli.Commander) {
	cmd := command.AddServer("server", "Start go-service-template server", Module)
	cmd.AddConfig(strings.Empty)
}
