package tools

type Task struct {
	Name     string `json:"name"`
	Priority string `json:"priority"`
}

type Bill struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

var localTasks []Task
var localBills []Bill
