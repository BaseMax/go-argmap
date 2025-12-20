#!/bin/bash
# Quick demonstration of go-argmap functionality

set -e

echo "╔════════════════════════════════════════════════════════════╗"
echo "║          go-argmap - Argument Mapping Tool Demo           ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# Build the application
echo "→ Building application..."
go build -o go-argmap . > /dev/null 2>&1
echo "✓ Build successful"
echo ""

# Run tests
echo "→ Running unit tests..."
go test -v > /dev/null 2>&1
echo "✓ All tests passed"
echo ""

# Create a demonstration argument map
echo "→ Loading example argument map..."
cat example_climate.json | head -20
echo "  ..."
echo "✓ Example loaded (climate change argument)"
echo ""

# Show the features
cat << 'EOF'
╔════════════════════════════════════════════════════════════╗
║                     Key Features                           ║
╚════════════════════════════════════════════════════════════╝

✓ Interactive TUI (Terminal User Interface)
  • Keyboard-driven navigation
  • Color-coded interface with bubbletea/lipgloss
  • Multi-step forms for data entry
  • Scrollable viewports for long content

✓ Argument Graph Management
  • Claims: Main assertions or conclusions
  • Premises: Supporting reasons or evidence
  • Objections: Counter-arguments
  • Supports: Additional supporting evidence

✓ Relationship Building
  • Connect premises to claims
  • Add objections to any node
  • Create nested support structures
  • Automatic validation of node types

✓ Circular Reasoning Detection
  • Real-time prevention during creation
  • Graph-wide cycle detection
  • DFS-based algorithm
  • Clear error messages

✓ Visualization
  • ASCII tree rendering with Unicode characters
  • Shows support (✓) and objection (✗) relationships
  • Marks circular references
  • Configurable depth limit

✓ Data Persistence
  • JSON format (machine-readable)
  • Plain text format (human-readable)
  • Load existing argument maps
  • Preserves all relationships

╔════════════════════════════════════════════════════════════╗
║                    Quick Start Guide                       ║
╚════════════════════════════════════════════════════════════╝

1. Run the application:
   ./go-argmap

2. Create your first argument:
   • Press 1 to add a claim
   • Enter an ID (e.g., "C1")
   • Enter the claim text
   
3. Add supporting evidence:
   • Press 2 to add a premise
   • Enter ID and content
   • Optionally link to claim

4. Visualize your argument:
   • Press 5 to visualize tree
   • Enter the root node ID
   • Scroll with j/k or arrows

5. Save your work:
   • Press 8 to save
   • Enter filename (e.g., "my_argument.json")

6. Check for logical errors:
   • Press 7 to detect circular reasoning
   • Review any cycles found

╔════════════════════════════════════════════════════════════╗
║                    Example Usage                           ║
╚════════════════════════════════════════════════════════════╝

Try loading the included example:
  1. Run: ./go-argmap
  2. Press 9 (Load from File)
  3. Enter: example_climate.json
  4. Press 5 (Visualize Tree)
  5. Enter: C1

This demonstrates a complete argument structure about climate
change with premises, supports, and objections.

╔════════════════════════════════════════════════════════════╗
║                      Navigation Tips                       ║
╚════════════════════════════════════════════════════════════╝

Menu Navigation:
  • Number keys (1-9): Select options
  • ESC: Return to main menu
  • Ctrl+C or Q: Quit (from menu only)

Form Input:
  • Type normally for text input
  • Enter: Submit current step
  • ESC: Cancel and return to menu

List Views:
  • j or ↓: Scroll down
  • k or ↑: Scroll up
  • ESC: Return to menu

EOF

echo ""
echo "✓ Demo complete! Run './go-argmap' to start the application."
echo ""
