package plugin

import "testing"

func TestAggregateResults_Empty(t *testing.T) {
	resp := AggregateResults("task-001", nil)

	if resp.TaskID != "task-001" {
		t.Errorf("期望 TaskID=task-001，实际: %s", resp.TaskID)
	}
	if resp.Summary.Total != 0 {
		t.Errorf("期望 Total=0，实际: %d", resp.Summary.Total)
	}
	if resp.Summary.Success != 0 {
		t.Errorf("期望 Success=0，实际: %d", resp.Summary.Success)
	}
	if resp.Results == nil {
		t.Error("Results 不应为 nil")
	}
}

func TestAggregateResults_SuccessAndFailed(t *testing.T) {
	results := []PluginResult{
		{PluginName: "p1", Version: "1.0", Status: ExecutionStatusSuccess},
		{PluginName: "p2", Version: "1.0", Status: ExecutionStatusSuccess},
		{PluginName: "p3", Version: "1.0", Status: ExecutionStatusFailed},
	}

	resp := AggregateResults("task-001", results)

	if resp.Summary.Total != 3 {
		t.Errorf("期望 Total=3，实际: %d", resp.Summary.Total)
	}
	if resp.Summary.Success != 2 {
		t.Errorf("期望 Success=2，实际: %d", resp.Summary.Success)
	}
	if resp.Summary.Failed != 1 {
		t.Errorf("期望 Failed=1，实际: %d", resp.Summary.Failed)
	}
	if resp.Summary.Disabled != 0 {
		t.Errorf("期望 Disabled=0，实际: %d", resp.Summary.Disabled)
	}
	if resp.Summary.Timeout != 0 {
		t.Errorf("期望 Timeout=0，实际: %d", resp.Summary.Timeout)
	}
	if len(resp.Results) != 3 {
		t.Errorf("期望 Results 长度为 3，实际: %d", len(resp.Results))
	}
}

func TestAggregateResults_AllStatuses(t *testing.T) {
	results := []PluginResult{
		{PluginName: "p1", Version: "1.0", Status: ExecutionStatusSuccess},
		{PluginName: "p2", Version: "1.0", Status: ExecutionStatusFailed},
		{PluginName: "p3", Version: "1.0", Status: ExecutionStatusDisabled},
		{PluginName: "p4", Version: "1.0", Status: ExecutionStatusTimeout},
		{PluginName: "p5", Version: "1.0", Status: ExecutionStatusSuccess},
	}

	resp := AggregateResults("task-002", results)

	if resp.TaskID != "task-002" {
		t.Errorf("期望 TaskID=task-002，实际: %s", resp.TaskID)
	}
	if resp.Summary.Total != 5 {
		t.Errorf("期望 Total=5，实际: %d", resp.Summary.Total)
	}
	if resp.Summary.Success != 2 {
		t.Errorf("期望 Success=2，实际: %d", resp.Summary.Success)
	}
	if resp.Summary.Failed != 1 {
		t.Errorf("期望 Failed=1，实际: %d", resp.Summary.Failed)
	}
	if resp.Summary.Disabled != 1 {
		t.Errorf("期望 Disabled=1，实际: %d", resp.Summary.Disabled)
	}
	if resp.Summary.Timeout != 1 {
		t.Errorf("期望 Timeout=1，实际: %d", resp.Summary.Timeout)
	}
}

func TestAggregateResults_Single(t *testing.T) {
	results := []PluginResult{
		{PluginName: "p1", Version: "1.0", Status: ExecutionStatusSuccess, DurationMS: 42},
	}

	resp := AggregateResults("t", results)

	if resp.Summary.Total != 1 {
		t.Errorf("期望 Total=1，实际: %d", resp.Summary.Total)
	}
	if resp.Summary.Success != 1 {
		t.Errorf("期望 Success=1，实际: %d", resp.Summary.Success)
	}
	if resp.Results[0].DurationMS != 42 {
		t.Errorf("DurationMS 应保持原值")
	}
}
