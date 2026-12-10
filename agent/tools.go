package agent

// ToolSet represents a collection of available tools for a task.
type ToolSet struct {
	tools map[string]bool
}

// NewToolSet creates a new ToolSet. If taskContext is empty, tools are task-less.
func NewToolSet(taskContext string) *ToolSet {
	ts := &ToolSet{
		tools: make(map[string]bool),
	}
	ts.registerDefaultTools(taskContext)
	return ts
}

// registerDefaultTools registers tools, excluding per-task egress proxy when task context available.
func (ts *ToolSet) registerDefaultTools(taskContext string) {
	// Core tools that are always available
	ts.tools["record_fact"] = true
	ts.tools["execute_command"] = true
	ts.tools["web_fetch"] = true

	// Per-task egress proxy is excluded from tool set when task context is provided
	// This prevents the proxy from being treated as a resolvable target
	if taskContext != "" {
		// Do NOT register "record_coverage" or "egress_proxy" tools when task context exists
		// The per-task egress (artex-egress-<task>:3128) is infrastructure, not a target tool
	}

	// If no task context, register all tools (task-less mode)
	if taskContext == "" {
		ts.tools["record_coverage"] = true
		ts.tools["egress_proxy"] = true
	}
}

// DropCoverageTools removes coverage-only tools from the tool set.
// This is called in agent/worker.go to filter out coverage tools.
func (ts *ToolSet) DropCoverageTools() {
	for tool := range ts.tools {
		if len(tool) > 7 && tool[:7] == "record_" {
			delete(ts.tools, tool)
		}
	}
}

// HasTool checks if a tool is available in the set.
func (ts *ToolSet) HasTool(name string) bool {
	return ts.tools[name]
}

// Tools returns the list of available tool names.
func (ts *ToolSet) Tools() []string {
	var result []string
	for name := range ts.tools {
		result = append(result, name)
	}
	return result
}

// Companies returns the set of companies associated with this tool set.
func (ts *ToolSet) Companies() map[string]bool {
	// In a minimal implementation, return empty or basic company mapping
	return map[string]bool{}
}

// SetAssetStore sets the asset store for the tool set.
func (ts *ToolSet) SetAssetStore(as interface{}, companies map[string]bool) {
	// Minimal implementation: no-op for this checkpoint
	_ = as
	_ = companies
}

// SetLogger sets the logger for the tool set.
func (ts *ToolSet) SetLogger(l interface{}) {
	_ = l
}
