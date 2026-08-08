package productivity

import (
	"first_agent/bots/productivity/agents"
	"first_agent/bots/productivity/prompts"
	"first_agent/model"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
)

func GetBot() agent.Agent {
	prompt := prompts.ProdcutivityBotPrompt
	subAgents := []agent.Agent{
		agents.NewBillsAgent(),
		agents.NewTasksAgent(),
	}

	mainAgent, err := llmagent.New(llmagent.Config{
		Model:       model.GetModel(),
		Name:        "productivity_agent",
		Description: "Helpful productivity assitant",
		Instruction: prompt,
		SubAgents:   subAgents,
	})
	if err != nil {
		panic(err)
	}

	return mainAgent
}
