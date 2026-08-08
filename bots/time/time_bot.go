package time

import (
	"first_agent/model"
	"fmt"
	"time"

	_ "embed"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

//go:embed time_agent.md
var timeAgentPrompt string

type WhaterToolArgs struct {
	City string `json:"city"`
}

func handlerGetTimeTool(ctx agent.Context, _ struct{}) (string, error) {
	now := time.Now()
	return now.String(), nil
}

func handerGetWeatherTool(ctx agent.Context, args WhaterToolArgs) (string, error) {
	return fmt.Sprintf("El clima en %s es cálido", args.City), nil
}

func GetBot() agent.Agent {
	timeTool, err := functiontool.New(
		functiontool.Config{
			Name:        "time_tool",
			Description: "Returns the current time.",
		},
		handlerGetTimeTool,
	)
	if err != nil {
		panic(err)
	}

	weatherTool, err := functiontool.New(
		functiontool.Config{
			Name:        "weather_tool",
			Description: "Returns the wather of a city.",
		},
		handerGetWeatherTool,
	)
	if err != nil {
		panic(err)
	}

	timeAgent, err := llmagent.New(llmagent.Config{
		Name:        "weather_time_agent",
		Model:       model.GetModel(),
		Description: "Agent to answer questions about the time and weather in a city.",
		Instruction: timeAgentPrompt,
		Tools: []tool.Tool{
			weatherTool,
			timeTool,
		},
	})
	if err != nil {
		panic(err)
	}

	return timeAgent
}
