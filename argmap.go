package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// NodeType represents the type of argument node
type NodeType string

const (
	NodeTypeClaim     NodeType = "claim"
	NodeTypePremise   NodeType = "premise"
	NodeTypeObjection NodeType = "objection"
	NodeTypeSupport   NodeType = "support"
)

// Node represents a single argument node
type Node struct {
	ID          string   `json:"id"`
	Type        NodeType `json:"type"`
	Content     string   `json:"content"`
	SupportedBy []string `json:"supported_by,omitempty"` // IDs of supporting nodes
	ObjectedBy  []string `json:"objected_by,omitempty"`  // IDs of objecting nodes
}

// ArgumentGraph represents the entire argument structure
type ArgumentGraph struct {
	Nodes map[string]*Node `json:"nodes"`
}

// NewArgumentGraph creates a new empty argument graph
func NewArgumentGraph() *ArgumentGraph {
	return &ArgumentGraph{
		Nodes: make(map[string]*Node),
	}
}

// AddNode adds a new node to the graph
func (ag *ArgumentGraph) AddNode(id, content string, nodeType NodeType) error {
	if _, exists := ag.Nodes[id]; exists {
		return fmt.Errorf("node with ID %s already exists", id)
	}
	
	ag.Nodes[id] = &Node{
		ID:          id,
		Type:        nodeType,
		Content:     content,
		SupportedBy: []string{},
		ObjectedBy:  []string{},
	}
	
	return nil
}

// AddSupport adds a support relationship from supportID to targetID
func (ag *ArgumentGraph) AddSupport(targetID, supportID string) error {
	target, targetExists := ag.Nodes[targetID]
	if !targetExists {
		return fmt.Errorf("target node %s does not exist", targetID)
	}
	
	support, supportExists := ag.Nodes[supportID]
	if !supportExists {
		return fmt.Errorf("support node %s does not exist", supportID)
	}
	
	if support.Type != NodeTypeSupport && support.Type != NodeTypePremise {
		return fmt.Errorf("node %s is not a support or premise", supportID)
	}
	
	// Check for circular reasoning
	if ag.wouldCreateCycle(supportID, targetID) {
		return fmt.Errorf("adding this support would create circular reasoning")
	}
	
	target.SupportedBy = append(target.SupportedBy, supportID)
	return nil
}

// AddObjection adds an objection relationship from objectionID to targetID
func (ag *ArgumentGraph) AddObjection(targetID, objectionID string) error {
	target, targetExists := ag.Nodes[targetID]
	if !targetExists {
		return fmt.Errorf("target node %s does not exist", targetID)
	}
	
	objection, objectionExists := ag.Nodes[objectionID]
	if !objectionExists {
		return fmt.Errorf("objection node %s does not exist", objectionID)
	}
	
	if objection.Type != NodeTypeObjection {
		return fmt.Errorf("node %s is not an objection", objectionID)
	}
	
	// Check for circular reasoning
	if ag.wouldCreateCycle(objectionID, targetID) {
		return fmt.Errorf("adding this objection would create circular reasoning")
	}
	
	target.ObjectedBy = append(target.ObjectedBy, objectionID)
	return nil
}

// wouldCreateCycle checks if adding an edge would create a cycle
// When adding support/objection from 'from' to 'to', we add 'from' to 'to's list.
// This creates a directed edge to -> from in the dependency graph.
// A cycle exists if we can reach 'to' starting from 'from' following existing edges.
func (ag *ArgumentGraph) wouldCreateCycle(from, to string) bool {
	// If from == to, it's a self-loop
	if from == to {
		return true
	}
	
	// Check if 'to' is reachable from 'from' following the dependency edges
	visited := make(map[string]bool)
	return ag.canReach(from, to, visited)
}

// canReach checks if 'target' is reachable from 'start' following dependency edges
// A node X depends on nodes in X.SupportedBy and X.ObjectedBy
func (ag *ArgumentGraph) canReach(start, target string, visited map[string]bool) bool {
	if start == target {
		return true
	}
	
	if visited[start] {
		return false
	}
	
	visited[start] = true
	
	node, exists := ag.Nodes[start]
	if !exists {
		return false
	}
	
	// Follow the dependency edges: a node depends on its supports and objections
	for _, supportID := range node.SupportedBy {
		if ag.canReach(supportID, target, visited) {
			return true
		}
	}
	
	for _, objectionID := range node.ObjectedBy {
		if ag.canReach(objectionID, target, visited) {
			return true
		}
	}
	
	return false
}

// DetectCircularReasoning detects all circular reasoning in the graph
func (ag *ArgumentGraph) DetectCircularReasoning() [][]string {
	cycles := [][]string{}
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	
	for nodeID := range ag.Nodes {
		if !visited[nodeID] {
			path := []string{}
			ag.detectCyclesDFS(nodeID, visited, recStack, path, &cycles)
		}
	}
	
	return cycles
}

// detectCyclesDFS performs DFS to detect cycles
func (ag *ArgumentGraph) detectCyclesDFS(nodeID string, visited, recStack map[string]bool, path []string, cycles *[][]string) {
	visited[nodeID] = true
	recStack[nodeID] = true
	path = append(path, nodeID)
	
	node, exists := ag.Nodes[nodeID]
	if !exists {
		recStack[nodeID] = false
		return
	}
	
	neighbors := append(node.SupportedBy, node.ObjectedBy...)
	
	for _, neighborID := range neighbors {
		if !visited[neighborID] {
			ag.detectCyclesDFS(neighborID, visited, recStack, path, cycles)
		} else if recStack[neighborID] {
			// Found a cycle
			cycleStart := -1
			for i, id := range path {
				if id == neighborID {
					cycleStart = i
					break
				}
			}
			if cycleStart >= 0 {
				cycle := append([]string{}, path[cycleStart:]...)
				cycle = append(cycle, neighborID)
				*cycles = append(*cycles, cycle)
			}
		}
	}
	
	recStack[nodeID] = false
}

// RenderTree renders the argument tree starting from a root node
func (ag *ArgumentGraph) RenderTree(rootID string, maxDepth int) string {
	var sb strings.Builder
	visited := make(map[string]bool)
	ag.renderTreeRecursive(rootID, 0, maxDepth, "", &sb, visited)
	return sb.String()
}

// renderTreeRecursive recursively renders the tree
func (ag *ArgumentGraph) renderTreeRecursive(nodeID string, depth, maxDepth int, prefix string, sb *strings.Builder, visited map[string]bool) {
	if depth > maxDepth {
		return
	}
	
	node, exists := ag.Nodes[nodeID]
	if !exists {
		return
	}
	
	// Check for cycles
	if visited[nodeID] {
		sb.WriteString(fmt.Sprintf("%s[%s] %s (CIRCULAR REFERENCE)\n", prefix, node.Type, node.ID))
		return
	}
	
	visited[nodeID] = true
	
	// Write current node
	sb.WriteString(fmt.Sprintf("%s[%s] %s: %s\n", prefix, node.Type, node.ID, node.Content))
	
	// Render supports
	if len(node.SupportedBy) > 0 {
		for i, supportID := range node.SupportedBy {
			isLast := i == len(node.SupportedBy)-1 && len(node.ObjectedBy) == 0
			connector := "├── "
			newPrefix := prefix + "│   "
			if isLast {
				connector = "└── "
				newPrefix = prefix + "    "
			}
			sb.WriteString(fmt.Sprintf("%s%s✓ Support: ", prefix, connector))
			ag.renderTreeRecursive(supportID, depth+1, maxDepth, newPrefix, sb, visited)
		}
	}
	
	// Render objections
	if len(node.ObjectedBy) > 0 {
		for i, objectionID := range node.ObjectedBy {
			isLast := i == len(node.ObjectedBy)-1
			connector := "├── "
			newPrefix := prefix + "│   "
			if isLast {
				connector = "└── "
				newPrefix = prefix + "    "
			}
			sb.WriteString(fmt.Sprintf("%s%s✗ Objection: ", prefix, connector))
			ag.renderTreeRecursive(objectionID, depth+1, maxDepth, newPrefix, sb, visited)
		}
	}
	
	visited[nodeID] = false
}

// SaveToJSON saves the argument graph to a JSON file
func (ag *ArgumentGraph) SaveToJSON(filename string) error {
	data, err := json.MarshalIndent(ag, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	
	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	
	return nil
}

// LoadFromJSON loads the argument graph from a JSON file
func LoadFromJSON(filename string) (*ArgumentGraph, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	
	var ag ArgumentGraph
	err = json.Unmarshal(data, &ag)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}
	
	return &ag, nil
}

// SaveToText saves the argument graph to a plain text file
func (ag *ArgumentGraph) SaveToText(filename string) error {
	var sb strings.Builder
	
	sb.WriteString("=== Argument Map ===\n\n")
	
	// Group nodes by type
	claims := []*Node{}
	premises := []*Node{}
	objections := []*Node{}
	supports := []*Node{}
	
	for _, node := range ag.Nodes {
		switch node.Type {
		case NodeTypeClaim:
			claims = append(claims, node)
		case NodeTypePremise:
			premises = append(premises, node)
		case NodeTypeObjection:
			objections = append(objections, node)
		case NodeTypeSupport:
			supports = append(supports, node)
		}
	}
	
	// Write claims
	sb.WriteString("Claims:\n")
	for _, node := range claims {
		sb.WriteString(fmt.Sprintf("  - [%s] %s\n", node.ID, node.Content))
		if len(node.SupportedBy) > 0 {
			sb.WriteString(fmt.Sprintf("    Supported by: %s\n", strings.Join(node.SupportedBy, ", ")))
		}
		if len(node.ObjectedBy) > 0 {
			sb.WriteString(fmt.Sprintf("    Objected by: %s\n", strings.Join(node.ObjectedBy, ", ")))
		}
	}
	sb.WriteString("\n")
	
	// Write premises
	sb.WriteString("Premises:\n")
	for _, node := range premises {
		sb.WriteString(fmt.Sprintf("  - [%s] %s\n", node.ID, node.Content))
		if len(node.SupportedBy) > 0 {
			sb.WriteString(fmt.Sprintf("    Supported by: %s\n", strings.Join(node.SupportedBy, ", ")))
		}
		if len(node.ObjectedBy) > 0 {
			sb.WriteString(fmt.Sprintf("    Objected by: %s\n", strings.Join(node.ObjectedBy, ", ")))
		}
	}
	sb.WriteString("\n")
	
	// Write objections
	sb.WriteString("Objections:\n")
	for _, node := range objections {
		sb.WriteString(fmt.Sprintf("  - [%s] %s\n", node.ID, node.Content))
	}
	sb.WriteString("\n")
	
	// Write supports
	sb.WriteString("Supports:\n")
	for _, node := range supports {
		sb.WriteString(fmt.Sprintf("  - [%s] %s\n", node.ID, node.Content))
	}
	sb.WriteString("\n")
	
	// Detect circular reasoning
	cycles := ag.DetectCircularReasoning()
	if len(cycles) > 0 {
		sb.WriteString("⚠ WARNING: Circular Reasoning Detected!\n")
		for i, cycle := range cycles {
			sb.WriteString(fmt.Sprintf("  Cycle %d: %s\n", i+1, strings.Join(cycle, " -> ")))
		}
		sb.WriteString("\n")
	}
	
	err := os.WriteFile(filename, []byte(sb.String()), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	
	return nil
}

// GetAllNodes returns all nodes as a slice
func (ag *ArgumentGraph) GetAllNodes() []*Node {
	nodes := make([]*Node, 0, len(ag.Nodes))
	for _, node := range ag.Nodes {
		nodes = append(nodes, node)
	}
	return nodes
}

// GetNodesByType returns all nodes of a specific type
func (ag *ArgumentGraph) GetNodesByType(nodeType NodeType) []*Node {
	nodes := []*Node{}
	for _, node := range ag.Nodes {
		if node.Type == nodeType {
			nodes = append(nodes, node)
		}
	}
	return nodes
}
