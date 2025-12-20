package main

import (
	"os"
	"testing"
)

func TestNewArgumentGraph(t *testing.T) {
	ag := NewArgumentGraph()
	if ag == nil {
		t.Fatal("NewArgumentGraph returned nil")
	}
	if ag.Nodes == nil {
		t.Fatal("Nodes map is nil")
	}
	if len(ag.Nodes) != 0 {
		t.Errorf("Expected empty graph, got %d nodes", len(ag.Nodes))
	}
}

func TestAddNode(t *testing.T) {
	ag := NewArgumentGraph()

	// Test adding a claim
	err := ag.AddNode("C1", "Climate change is real", NodeTypeClaim)
	if err != nil {
		t.Errorf("Failed to add claim: %v", err)
	}

	if len(ag.Nodes) != 1 {
		t.Errorf("Expected 1 node, got %d", len(ag.Nodes))
	}

	node, exists := ag.Nodes["C1"]
	if !exists {
		t.Fatal("Node C1 does not exist")
	}

	if node.Type != NodeTypeClaim {
		t.Errorf("Expected type claim, got %s", node.Type)
	}

	if node.Content != "Climate change is real" {
		t.Errorf("Expected content 'Climate change is real', got '%s'", node.Content)
	}

	// Test adding duplicate
	err = ag.AddNode("C1", "Another claim", NodeTypeClaim)
	if err == nil {
		t.Error("Expected error when adding duplicate node, got nil")
	}
}

func TestAddSupport(t *testing.T) {
	ag := NewArgumentGraph()

	// Add nodes
	ag.AddNode("C1", "Climate change is real", NodeTypeClaim)
	ag.AddNode("P1", "Global temperatures are rising", NodeTypePremise)

	// Add support relationship
	err := ag.AddSupport("C1", "P1")
	if err != nil {
		t.Errorf("Failed to add support: %v", err)
	}

	claim := ag.Nodes["C1"]
	if len(claim.SupportedBy) != 1 {
		t.Errorf("Expected 1 support, got %d", len(claim.SupportedBy))
	}

	if claim.SupportedBy[0] != "P1" {
		t.Errorf("Expected support from P1, got %s", claim.SupportedBy[0])
	}
}

func TestAddObjection(t *testing.T) {
	ag := NewArgumentGraph()

	// Add nodes
	ag.AddNode("C1", "Climate change is real", NodeTypeClaim)
	ag.AddNode("O1", "Data is unreliable", NodeTypeObjection)

	// Add objection relationship
	err := ag.AddObjection("C1", "O1")
	if err != nil {
		t.Errorf("Failed to add objection: %v", err)
	}

	claim := ag.Nodes["C1"]
	if len(claim.ObjectedBy) != 1 {
		t.Errorf("Expected 1 objection, got %d", len(claim.ObjectedBy))
	}

	if claim.ObjectedBy[0] != "O1" {
		t.Errorf("Expected objection from O1, got %s", claim.ObjectedBy[0])
	}
}

func TestCircularReasoningDetection(t *testing.T) {
	ag := NewArgumentGraph()

	// Create a simple cycle: C1 -> P1 -> P2 -> P1 (circular)
	ag.AddNode("C1", "Claim 1", NodeTypeClaim)
	ag.AddNode("P1", "Premise 1", NodeTypePremise)
	ag.AddNode("P2", "Premise 2", NodeTypePremise)

	ag.AddSupport("C1", "P1")
	ag.AddSupport("P1", "P2")

	// Try to create a cycle by making P1 support P2 when P2 already supports P1
	err := ag.AddSupport("P2", "P1")
	if err == nil {
		t.Error("Expected error when creating circular reasoning, got nil")
	}

	if err.Error() != "adding this support would create circular reasoning" {
		t.Errorf("Expected circular reasoning error, got: %v", err)
	}
}

func TestDetectCircularReasoning(t *testing.T) {
	ag := NewArgumentGraph()

	// Add nodes without cycles
	ag.AddNode("C1", "Claim 1", NodeTypeClaim)
	ag.AddNode("P1", "Premise 1", NodeTypePremise)
	ag.AddSupport("C1", "P1")

	cycles := ag.DetectCircularReasoning()
	if len(cycles) != 0 {
		t.Errorf("Expected 0 cycles, got %d", len(cycles))
	}
}

func TestSaveAndLoadJSON(t *testing.T) {
	ag := NewArgumentGraph()

	// Create a simple graph
	ag.AddNode("C1", "Climate change is real", NodeTypeClaim)
	ag.AddNode("P1", "Global temperatures are rising", NodeTypePremise)
	ag.AddSupport("C1", "P1")

	// Save to JSON
	filename := "/tmp/test_argmap.json"
	defer os.Remove(filename)

	err := ag.SaveToJSON(filename)
	if err != nil {
		t.Fatalf("Failed to save JSON: %v", err)
	}

	// Load from JSON
	loadedAg, err := LoadFromJSON(filename)
	if err != nil {
		t.Fatalf("Failed to load JSON: %v", err)
	}

	if len(loadedAg.Nodes) != len(ag.Nodes) {
		t.Errorf("Expected %d nodes, got %d", len(ag.Nodes), len(loadedAg.Nodes))
	}

	claim, exists := loadedAg.Nodes["C1"]
	if !exists {
		t.Fatal("Claim C1 not found in loaded graph")
	}

	if claim.Content != "Climate change is real" {
		t.Errorf("Expected 'Climate change is real', got '%s'", claim.Content)
	}

	if len(claim.SupportedBy) != 1 || claim.SupportedBy[0] != "P1" {
		t.Error("Support relationship not preserved")
	}
}

func TestSaveToText(t *testing.T) {
	ag := NewArgumentGraph()

	// Create a simple graph
	ag.AddNode("C1", "Climate change is real", NodeTypeClaim)
	ag.AddNode("P1", "Global temperatures are rising", NodeTypePremise)
	ag.AddSupport("C1", "P1")

	// Save to text
	filename := "/tmp/test_argmap.txt"
	defer os.Remove(filename)

	err := ag.SaveToText(filename)
	if err != nil {
		t.Fatalf("Failed to save text: %v", err)
	}

	// Check file exists
	_, err = os.Stat(filename)
	if err != nil {
		t.Fatalf("Text file not created: %v", err)
	}
}

func TestRenderTree(t *testing.T) {
	ag := NewArgumentGraph()

	// Create a simple graph
	ag.AddNode("C1", "Climate change is real", NodeTypeClaim)
	ag.AddNode("P1", "Global temperatures are rising", NodeTypePremise)
	ag.AddSupport("C1", "P1")

	tree := ag.RenderTree("C1", 10)
	if tree == "" {
		t.Error("RenderTree returned empty string")
	}

	if !contains(tree, "C1") {
		t.Error("Tree doesn't contain node C1")
	}

	if !contains(tree, "P1") {
		t.Error("Tree doesn't contain node P1")
	}
}

func TestGetNodesByType(t *testing.T) {
	ag := NewArgumentGraph()

	ag.AddNode("C1", "Claim 1", NodeTypeClaim)
	ag.AddNode("C2", "Claim 2", NodeTypeClaim)
	ag.AddNode("P1", "Premise 1", NodeTypePremise)
	ag.AddNode("O1", "Objection 1", NodeTypeObjection)

	claims := ag.GetNodesByType(NodeTypeClaim)
	if len(claims) != 2 {
		t.Errorf("Expected 2 claims, got %d", len(claims))
	}

	premises := ag.GetNodesByType(NodeTypePremise)
	if len(premises) != 1 {
		t.Errorf("Expected 1 premise, got %d", len(premises))
	}

	objections := ag.GetNodesByType(NodeTypeObjection)
	if len(objections) != 1 {
		t.Errorf("Expected 1 objection, got %d", len(objections))
	}

	supports := ag.GetNodesByType(NodeTypeSupport)
	if len(supports) != 0 {
		t.Errorf("Expected 0 supports, got %d", len(supports))
	}
}

func TestInvalidRelationships(t *testing.T) {
	ag := NewArgumentGraph()

	ag.AddNode("C1", "Claim 1", NodeTypeClaim)
	ag.AddNode("C2", "Claim 2", NodeTypeClaim)

	// Try to add support with a claim (should fail - only premise/support can support)
	err := ag.AddSupport("C1", "C2")
	if err == nil {
		t.Error("Expected error when using claim as support")
	}

	// Add valid objection
	ag.AddNode("O1", "Objection 1", NodeTypeObjection)
	err = ag.AddObjection("C1", "O1")
	if err != nil {
		t.Errorf("Valid objection failed: %v", err)
	}

	// Try to use non-objection as objection
	ag.AddNode("P1", "Premise 1", NodeTypePremise)
	err = ag.AddObjection("C1", "P1")
	if err == nil {
		t.Error("Expected error when using premise as objection")
	}
}

func TestNonExistentNodes(t *testing.T) {
	ag := NewArgumentGraph()

	ag.AddNode("C1", "Claim 1", NodeTypeClaim)

	// Try to add support with non-existent support node
	err := ag.AddSupport("C1", "P1")
	if err == nil {
		t.Error("Expected error when support node doesn't exist")
	}

	// Try to add support to non-existent target
	ag.AddNode("P1", "Premise 1", NodeTypePremise)
	err = ag.AddSupport("C2", "P1")
	if err == nil {
		t.Error("Expected error when target node doesn't exist")
	}

	// Try to add objection with non-existent objection node
	err = ag.AddObjection("C1", "O1")
	if err == nil {
		t.Error("Expected error when objection node doesn't exist")
	}

	// Try to add objection to non-existent target
	ag.AddNode("O1", "Objection 1", NodeTypeObjection)
	err = ag.AddObjection("C2", "O1")
	if err == nil {
		t.Error("Expected error when target node doesn't exist")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsInner(s, substr)))
}

func containsInner(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
