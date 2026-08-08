package prompts

import _ "embed"

//go:embed bill_agent.md
var BillAgentPrompt string

//go:embed task_agent.md
var TaskAgentPrompt string

//go:embed productivity_bot.md
var ProdcutivityBotPrompt string
