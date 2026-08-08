package tools

import (
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

type BillsResponse struct {
	Bills   []Bill `json:"bills"`
	Success bool   `json:"success"`
}

func handlerGetBillsTool(ctx agent.Context, _ struct{}) (BillsResponse, error) {
	return BillsResponse{
		Bills:   localBills,
		Success: true,
	}, nil
}

func GetBillsTool() tool.Tool {
	tool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_bills_tool",
			Description: "Returns the user bills.",
		},
		handlerGetBillsTool,
	)
	if err != nil {
		panic(err)
	}

	return tool
}
