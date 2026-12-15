module github.com/WolfieLeader/agentic-kit

go 1.27.5

require (
	go.yaml.in/yaml/v4 v4.0.0
	golang.org/x/mod v0.44.0
	golang.org/x/tools v0.54.0
	mvdan.cc/sh/v3 v3.15.0
)

require golang.org/x/sync v0.25.0 // indirect

tool (
	github.com/WolfieLeader/agentic-kit/cmd/kit
	github.com/WolfieLeader/agentic-kit/guard/cmd/agent-guard
	github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet
)
