package agents

import (
	_ "embed"
	"first_agent/bots/productivity/prompts"
	"first_agent/bots/productivity/tools"
	"first_agent/model"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/tool"
)

func NewTasksAgent() agent.Agent {
	prompt := prompts.TaskAgentPrompt

	tools := []tool.Tool{
		tools.AddTaskTool(),
		tools.GetTasksTool(),
	}

	agent, err := llmagent.New(llmagent.Config{
		Name:        "tasks_agent",
		Model:       model.GetModel(),
		Description: "Get and add tasks.",
		Instruction: prompt,
		Tools:       tools,
	})
	if err != nil {
		panic(err)
	}

	return agent
}
