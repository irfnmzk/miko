package setup

import (
	"context"
	"runtime"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
)

type Options struct {
	Agent          func(ctx context.Context) harness.Readiness
	BuiltIn        func(ctx context.Context) api.ComputerCheck
	OtherComputers func(ctx context.Context) int
	Runtime        string
	System         string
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
	builtIn := service.options.BuiltIn(ctx)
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
		Computer: api.ComputerSetup{
			Ready:          builtIn.Online,
			Message:        builtIn.Message,
			Runtime:        service.options.Runtime,
			OtherComputers: service.options.OtherComputers(ctx),
		},
	}
}
