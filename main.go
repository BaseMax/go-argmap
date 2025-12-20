package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ViewState represents the current view in the TUI
type ViewState int

const (
	ViewMenu ViewState = iota
	ViewAddClaim
	ViewAddPremise
	ViewAddObjection
	ViewAddSupport
	ViewShowTree
	ViewListNodes
	ViewSave
	ViewLoad
	ViewCircularCheck
)

// Model represents the application state
type Model struct {
	graph         *ArgumentGraph
	state         ViewState
	textInput     textinput.Model
	viewport      viewport.Model
	selectedNode  string
	targetNode    string
	message       string
	filename      string
	ready         bool
	width         int
	height        int
	inputStep     int // For multi-step input forms
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			PaddingLeft(2).
			PaddingRight(2)

	menuStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))
)

// initialModel creates the initial model
func initialModel() Model {
	ti := textinput.New()
	ti.Placeholder = ""
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 80

	return Model{
		graph:     NewArgumentGraph(),
		state:     ViewMenu,
		textInput: ti,
		filename:  "argmap.json",
		inputStep: 0,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-10)
			m.viewport.YPosition = 0
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - 10
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.state == ViewMenu {
				return m, tea.Quit
			}
			// Return to menu from other views
			m.state = ViewMenu
			m.message = ""
			m.inputStep = 0
			m.textInput.SetValue("")
			return m, nil

		case "esc":
			// Return to menu
			m.state = ViewMenu
			m.message = ""
			m.inputStep = 0
			m.textInput.SetValue("")
			return m, nil
		}

		// Handle view-specific input
		switch m.state {
		case ViewMenu:
			return m.updateMenu(msg)
		case ViewAddClaim, ViewAddPremise, ViewAddObjection, ViewAddSupport:
			return m.updateAddNode(msg)
		case ViewShowTree:
			return m.updateShowTree(msg)
		case ViewListNodes:
			return m.updateListNodes(msg)
		case ViewSave, ViewLoad:
			return m.updateFilename(msg)
		case ViewCircularCheck:
			return m.updateCircularCheck(msg)
		}
	}

	// Update text input
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

// updateMenu handles menu navigation
func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "1":
		m.state = ViewAddClaim
		m.textInput.Placeholder = "Enter claim ID (e.g., C1)"
		m.textInput.SetValue("")
		m.textInput.Focus()
		m.inputStep = 0
		m.message = ""
	case "2":
		m.state = ViewAddPremise
		m.textInput.Placeholder = "Enter premise ID (e.g., P1)"
		m.textInput.SetValue("")
		m.textInput.Focus()
		m.inputStep = 0
		m.message = ""
	case "3":
		m.state = ViewAddObjection
		m.textInput.Placeholder = "Enter objection ID (e.g., O1)"
		m.textInput.SetValue("")
		m.textInput.Focus()
		m.inputStep = 0
		m.message = ""
	case "4":
		m.state = ViewAddSupport
		m.textInput.Placeholder = "Enter support ID (e.g., S1)"
		m.textInput.SetValue("")
		m.textInput.Focus()
		m.inputStep = 0
		m.message = ""
	case "5":
		m.state = ViewShowTree
		m.textInput.Placeholder = "Enter root node ID to visualize"
		m.textInput.SetValue("")
		m.textInput.Focus()
		m.message = ""
	case "6":
		m.state = ViewListNodes
		m.message = ""
	case "7":
		m.state = ViewCircularCheck
		m.message = ""
	case "8":
		m.state = ViewSave
		m.textInput.Placeholder = "Enter filename to save (default: argmap.json)"
		m.textInput.SetValue(m.filename)
		m.textInput.Focus()
		m.message = ""
	case "9":
		m.state = ViewLoad
		m.textInput.Placeholder = "Enter filename to load"
		m.textInput.SetValue(m.filename)
		m.textInput.Focus()
		m.message = ""
	}
	return m, nil
}

// updateAddNode handles adding a new node
func (m Model) updateAddNode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		value := strings.TrimSpace(m.textInput.Value())
		if value == "" {
			return m, nil
		}

		switch m.inputStep {
		case 0: // Getting ID
			m.selectedNode = value
			m.inputStep = 1
			m.textInput.SetValue("")
			m.textInput.Placeholder = "Enter content/description"
		case 1: // Getting content
			content := value
			var nodeType NodeType
			switch m.state {
			case ViewAddClaim:
				nodeType = NodeTypeClaim
			case ViewAddPremise:
				nodeType = NodeTypePremise
			case ViewAddObjection:
				nodeType = NodeTypeObjection
			case ViewAddSupport:
				nodeType = NodeTypeSupport
			}

			err := m.graph.AddNode(m.selectedNode, content, nodeType)
			if err != nil {
				m.message = errorStyle.Render(fmt.Sprintf("Error: %s", err))
			} else {
				m.message = successStyle.Render(fmt.Sprintf("✓ %s added successfully!", nodeType))
			}

			// Check if we need to add relationships
			if m.state == ViewAddObjection || m.state == ViewAddSupport {
				m.inputStep = 2
				m.textInput.SetValue("")
				m.textInput.Placeholder = "Enter target node ID (or press ESC to skip)"
			} else {
				m.state = ViewMenu
				m.inputStep = 0
			}
		case 2: // Getting target for objection/support
			targetID := value
			var err error
			if m.state == ViewAddObjection {
				err = m.graph.AddObjection(targetID, m.selectedNode)
			} else if m.state == ViewAddSupport {
				err = m.graph.AddSupport(targetID, m.selectedNode)
			}

			if err != nil {
				m.message = errorStyle.Render(fmt.Sprintf("Error adding relationship: %s", err))
			} else {
				m.message = successStyle.Render("✓ Relationship added successfully!")
			}
			m.state = ViewMenu
			m.inputStep = 0
		}
	}
	return m, nil
}

// updateShowTree handles tree visualization
func (m Model) updateShowTree(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "enter":
		rootID := strings.TrimSpace(m.textInput.Value())
		if rootID == "" {
			return m, nil
		}

		if _, exists := m.graph.Nodes[rootID]; !exists {
			m.message = errorStyle.Render(fmt.Sprintf("Node %s does not exist", rootID))
			return m, nil
		}

		tree := m.graph.RenderTree(rootID, 10)
		m.viewport.SetContent(tree)
		m.message = successStyle.Render(fmt.Sprintf("Tree for node %s:", rootID))
	case "j", "down":
		m.viewport, cmd = m.viewport.Update(msg)
	case "k", "up":
		m.viewport, cmd = m.viewport.Update(msg)
	}
	return m, cmd
}

// updateListNodes handles listing all nodes
func (m Model) updateListNodes(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "j", "down":
		m.viewport, cmd = m.viewport.Update(msg)
	case "k", "up":
		m.viewport, cmd = m.viewport.Update(msg)
	}
	return m, cmd
}

// updateFilename handles save/load operations
func (m Model) updateFilename(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		filename := strings.TrimSpace(m.textInput.Value())
		if filename == "" {
			filename = "argmap.json"
		}
		m.filename = filename

		var err error
		if m.state == ViewSave {
			// Determine format by extension
			if strings.HasSuffix(filename, ".txt") {
				err = m.graph.SaveToText(filename)
			} else {
				err = m.graph.SaveToJSON(filename)
			}
			if err != nil {
				m.message = errorStyle.Render(fmt.Sprintf("Error saving: %s", err))
			} else {
				m.message = successStyle.Render(fmt.Sprintf("✓ Saved to %s", filename))
			}
		} else if m.state == ViewLoad {
			graph, err := LoadFromJSON(filename)
			if err != nil {
				m.message = errorStyle.Render(fmt.Sprintf("Error loading: %s", err))
			} else {
				m.graph = graph
				m.message = successStyle.Render(fmt.Sprintf("✓ Loaded from %s", filename))
			}
		}
		m.state = ViewMenu
		m.inputStep = 0
	}
	return m, nil
}

// updateCircularCheck handles circular reasoning detection
func (m Model) updateCircularCheck(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "j", "down":
		m.viewport, cmd = m.viewport.Update(msg)
	case "k", "up":
		m.viewport, cmd = m.viewport.Update(msg)
	}
	return m, cmd
}

// View renders the UI
func (m Model) View() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render(" Go Argument Mapper "))
	s.WriteString("\n\n")

	switch m.state {
	case ViewMenu:
		s.WriteString(m.viewMenu())
	case ViewAddClaim, ViewAddPremise, ViewAddObjection, ViewAddSupport:
		s.WriteString(m.viewAddNode())
	case ViewShowTree:
		s.WriteString(m.viewShowTree())
	case ViewListNodes:
		s.WriteString(m.viewListNodes())
	case ViewSave, ViewLoad:
		s.WriteString(m.viewFilename())
	case ViewCircularCheck:
		s.WriteString(m.viewCircularCheck())
	}

	if m.message != "" {
		s.WriteString("\n\n")
		s.WriteString(m.message)
	}

	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("Press ESC to return to menu | Ctrl+C or Q to quit"))

	return s.String()
}

// viewMenu renders the main menu
func (m Model) viewMenu() string {
	var s strings.Builder

	s.WriteString(menuStyle.Render("Main Menu"))
	s.WriteString("\n\n")
	s.WriteString("  1. Add Claim\n")
	s.WriteString("  2. Add Premise\n")
	s.WriteString("  3. Add Objection\n")
	s.WriteString("  4. Add Support\n")
	s.WriteString("  5. Visualize Argument Tree\n")
	s.WriteString("  6. List All Nodes\n")
	s.WriteString("  7. Check for Circular Reasoning\n")
	s.WriteString("  8. Save to File\n")
	s.WriteString("  9. Load from File\n")
	s.WriteString("\n")
	s.WriteString(infoStyle.Render(fmt.Sprintf("Current nodes: %d", len(m.graph.Nodes))))

	return s.String()
}

// viewAddNode renders the add node view
func (m Model) viewAddNode() string {
	var s strings.Builder

	nodeTypeName := ""
	switch m.state {
	case ViewAddClaim:
		nodeTypeName = "Claim"
	case ViewAddPremise:
		nodeTypeName = "Premise"
	case ViewAddObjection:
		nodeTypeName = "Objection"
	case ViewAddSupport:
		nodeTypeName = "Support"
	}

	s.WriteString(menuStyle.Render(fmt.Sprintf("Add %s", nodeTypeName)))
	s.WriteString("\n\n")

	stepText := ""
	switch m.inputStep {
	case 0:
		stepText = "Step 1/2: Enter ID"
	case 1:
		stepText = "Step 2/2: Enter Content"
	case 2:
		stepText = "Step 3/3: Enter Target Node (optional)"
	}

	s.WriteString(infoStyle.Render(stepText))
	s.WriteString("\n\n")
	s.WriteString(m.textInput.View())

	return s.String()
}

// viewShowTree renders the tree visualization view
func (m Model) viewShowTree() string {
	var s strings.Builder

	s.WriteString(menuStyle.Render("Visualize Argument Tree"))
	s.WriteString("\n\n")

	if m.message == "" {
		s.WriteString(infoStyle.Render("Enter the root node ID:"))
		s.WriteString("\n\n")
		s.WriteString(m.textInput.View())
	} else {
		s.WriteString(m.viewport.View())
		s.WriteString("\n")
		s.WriteString(helpStyle.Render("Use j/k or arrow keys to scroll"))
	}

	return s.String()
}

// viewListNodes renders the list of all nodes
func (m Model) viewListNodes() string {
	var s strings.Builder

	s.WriteString(menuStyle.Render("All Nodes"))
	s.WriteString("\n\n")

	if len(m.graph.Nodes) == 0 {
		s.WriteString(infoStyle.Render("No nodes in the graph."))
		return s.String()
	}

	var content strings.Builder
	
	// Group by type
	claims := m.graph.GetNodesByType(NodeTypeClaim)
	premises := m.graph.GetNodesByType(NodeTypePremise)
	objections := m.graph.GetNodesByType(NodeTypeObjection)
	supports := m.graph.GetNodesByType(NodeTypeSupport)

	if len(claims) > 0 {
		content.WriteString("📋 Claims:\n")
		for _, node := range claims {
			content.WriteString(fmt.Sprintf("  [%s] %s\n", node.ID, node.Content))
			if len(node.SupportedBy) > 0 {
				content.WriteString(fmt.Sprintf("    ✓ Supported by: %s\n", strings.Join(node.SupportedBy, ", ")))
			}
			if len(node.ObjectedBy) > 0 {
				content.WriteString(fmt.Sprintf("    ✗ Objected by: %s\n", strings.Join(node.ObjectedBy, ", ")))
			}
		}
		content.WriteString("\n")
	}

	if len(premises) > 0 {
		content.WriteString("📝 Premises:\n")
		for _, node := range premises {
			content.WriteString(fmt.Sprintf("  [%s] %s\n", node.ID, node.Content))
			if len(node.SupportedBy) > 0 {
				content.WriteString(fmt.Sprintf("    ✓ Supported by: %s\n", strings.Join(node.SupportedBy, ", ")))
			}
			if len(node.ObjectedBy) > 0 {
				content.WriteString(fmt.Sprintf("    ✗ Objected by: %s\n", strings.Join(node.ObjectedBy, ", ")))
			}
		}
		content.WriteString("\n")
	}

	if len(objections) > 0 {
		content.WriteString("✗ Objections:\n")
		for _, node := range objections {
			content.WriteString(fmt.Sprintf("  [%s] %s\n", node.ID, node.Content))
		}
		content.WriteString("\n")
	}

	if len(supports) > 0 {
		content.WriteString("✓ Supports:\n")
		for _, node := range supports {
			content.WriteString(fmt.Sprintf("  [%s] %s\n", node.ID, node.Content))
		}
		content.WriteString("\n")
	}

	m.viewport.SetContent(content.String())
	s.WriteString(m.viewport.View())
	s.WriteString("\n")
	s.WriteString(helpStyle.Render("Use j/k or arrow keys to scroll"))

	return s.String()
}

// viewFilename renders the save/load filename input
func (m Model) viewFilename() string {
	var s strings.Builder

	action := "Save"
	if m.state == ViewLoad {
		action = "Load"
	}

	s.WriteString(menuStyle.Render(fmt.Sprintf("%s Argument Map", action)))
	s.WriteString("\n\n")
	s.WriteString(infoStyle.Render(fmt.Sprintf("Enter filename (.json or .txt):")))
	s.WriteString("\n\n")
	s.WriteString(m.textInput.View())

	return s.String()
}

// viewCircularCheck renders the circular reasoning check view
func (m Model) viewCircularCheck() string {
	var s strings.Builder

	s.WriteString(menuStyle.Render("Circular Reasoning Detection"))
	s.WriteString("\n\n")

	cycles := m.graph.DetectCircularReasoning()

	var content strings.Builder
	
	if len(cycles) == 0 {
		content.WriteString(successStyle.Render("✓ No circular reasoning detected!"))
		content.WriteString("\n\nThe argument graph is free of circular dependencies.")
	} else {
		content.WriteString(errorStyle.Render(fmt.Sprintf("⚠ Found %d circular reasoning pattern(s):", len(cycles))))
		content.WriteString("\n\n")
		for i, cycle := range cycles {
			content.WriteString(fmt.Sprintf("Cycle %d: %s\n", i+1, strings.Join(cycle, " → ")))
			content.WriteString("\n")
		}
		content.WriteString("\n")
		content.WriteString(infoStyle.Render("Circular reasoning undermines logical validity. Consider revising these relationships."))
	}

	m.viewport.SetContent(content.String())
	s.WriteString(m.viewport.View())

	return s.String()
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
