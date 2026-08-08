package tools

import (
	"fmt"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

func handlerAddBillTool(_ agent.Context, bill Bill) (string, error) {
	localBills = append(localBills, bill)

	return fmt.Sprintf("He creado la factura %s, con valor %d", bill.Name, bill.Value), nil
}

func AddBillTool() tool.Tool {
	tool, err := functiontool.New(
		functiontool.Config{
			Name:        "add_bills_tool",
			Description: "Add user bill.",
		},
		handlerAddBillTool,
	)
	if err != nil {
		panic(err)
	}

	return tool
}
