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

func NewBillsAgent() agent.Agent {
	prompt := prompts.BillAgentPrompt

	tools := []tool.Tool{
		tools.AddBillTool(),
		tools.GetBillsTool(),
	}

	agent, err := llmagent.New(llmagent.Config{
		Name:        "bills_agent",
		Model:       model.GetModel(),
		Description: "Get and add bills.",
		Instruction: prompt,
		Tools:       tools,
	})
	if err != nil {
		panic(err)
	}

	return agent
}
