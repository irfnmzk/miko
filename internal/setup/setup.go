package setup

import (
	"context"
	"runtime"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
)

type Options struct {
	Agent         func(ctx context.Context) harness.Readiness
	BuiltIn       func(ctx context.Context) api.MachineCheck
	BuiltInOn     bool
	ThisPC        bool
	OtherMachines func(ctx context.Context) int
	Runtime       string
	System        string
}

type Service struct {
	options Options
}

func New(options Options) *Service {
	if options.System == "" {
		options.System = runtime.GOOS
	}
	if options.Runtime == "" {
		options.Runtime = "docker"
	}
	return &Service{options: options}
}

func (service *Service) Status(ctx context.Context) api.Setup {
	agent := service.options.Agent(ctx)
	return api.Setup{
		System: service.options.System,
		Agent: api.AgentSetup{
			Name:           agent.Name,
			Installed:      agent.Installed,
			SignedIn:       agent.SignedIn,
			Account:        agent.Account,
			InstallCommand: agent.InstallCommand,
			SignInCommand:  agent.SignInCommand,
		},
		Computer: service.computer(ctx),
	}
}

func (service *Service) computer(ctx context.Context) api.ComputerSetup {
	others := service.options.OtherMachines(ctx)
	setup := api.ComputerSetup{BuiltIn: service.options.BuiltInOn, Runtime: service.options.Runtime, OtherComputers: others}
	if service.options.ThisPC {
		setup.Ready = true
		return setup
	}
	if !service.options.BuiltInOn {
		setup.Ready = others > 0
		return setup
	}
	builtIn := service.options.BuiltIn(ctx)
	setup.Ready = builtIn.Online
	setup.Message = builtIn.Message
	return setup
}
