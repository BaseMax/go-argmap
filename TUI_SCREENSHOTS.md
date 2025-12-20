# go-argmap TUI Screenshots

This document shows the visual appearance of the go-argmap Terminal User Interface.

## Main Menu

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Main Menu

  1. Add Claim
  2. Add Premise
  3. Add Objection
  4. Add Support
  5. Visualize Argument Tree
  6. List All Nodes
  7. Check for Circular Reasoning
  8. Save to File
  9. Load from File

Current nodes: 5


Press ESC to return to menu | Ctrl+C or Q to quit
```

## Add Claim View (Step 1)

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Add Claim

Step 1/2: Enter ID

> C1_


Press ESC to return to menu | Ctrl+C or Q to quit
```

## Add Claim View (Step 2)

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Add Claim

Step 2/2: Enter Content

> Climate change is caused by human activity_


Press ESC to return to menu | Ctrl+C or Q to quit
```

## Success Message

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Main Menu

  1. Add Claim
  2. Add Premise
  3. Add Objection
  4. Add Support
  5. Visualize Argument Tree
  6. List All Nodes
  7. Check for Circular Reasoning
  8. Save to File
  9. Load from File

Current nodes: 1


✓ claim added successfully!

Press ESC to return to menu | Ctrl+C or Q to quit
```

## Visualize Argument Tree

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Visualize Argument Tree

✓ Tree for node C1:

[claim] C1: Climate change is caused by human activity
├── ✓ Support: 
│   [premise] P1: CO2 levels have increased by 50% since industrial revolution
├── ✓ Support: 
│   [premise] P2: Global temperature correlates with CO2 levels
│   └── ✓ Support: 
│       [support] S1: Ice core data shows this correlation over 800,000 years
└── ✗ Objection: 
    [objection] O1: Natural climate cycles could explain the warming


Use j/k or arrow keys to scroll

Press ESC to return to menu | Ctrl+C or Q to quit
```

## List All Nodes View

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

All Nodes

📋 Claims:
  [C1] Climate change is caused by human activity
    ✓ Supported by: P1, P2
    ✗ Objected by: O1

📝 Premises:
  [P1] CO2 levels have increased by 50% since the industrial revolution
  [P2] Global temperature correlates with CO2 levels
    ✓ Supported by: S1

✗ Objections:
  [O1] Natural climate cycles could explain the warming

✓ Supports:
  [S1] Ice core data shows this correlation over 800,000 years


Use j/k or arrow keys to scroll

Press ESC to return to menu | Ctrl+C or Q to quit
```

## Circular Reasoning Check (No Issues)

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Circular Reasoning Detection

✓ No circular reasoning detected!

The argument graph is free of circular dependencies.


Press ESC to return to menu | Ctrl+C or Q to quit
```

## Circular Reasoning Check (Issues Found)

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Circular Reasoning Detection

⚠ Found 1 circular reasoning pattern(s):

Cycle 1: P1 → P2 → P3 → P1

Circular reasoning undermines logical validity. Consider revising these 
relationships.


Press ESC to return to menu | Ctrl+C or Q to quit
```

## Save to File

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Save Argument Map

Enter filename (.json or .txt):

> climate_debate.json_


Press ESC to return to menu | Ctrl+C or Q to quit
```

## Error Message Example

```
╔══════════════════════════════════════════════════════════════════════╗
║                        Go Argument Mapper                            ║
╚══════════════════════════════════════════════════════════════════════╝

Add Support

Step 3/3: Enter Target Node (optional)

> C1_


Error adding relationship: adding this support would create circular reasoning

Press ESC to return to menu | Ctrl+C or Q to quit
```

## Features Highlighted in the TUI

### Visual Design
- **Title Bar**: Colored background with application name
- **Menu Items**: Numbered for easy keyboard navigation
- **Status Information**: Shows current node count
- **Color Coding**: 
  - Success messages in green (✓)
  - Errors in red (✗)
  - Info in purple/blue
  - Help text in gray

### User Experience
- **Multi-step Forms**: Clear step indicators (Step 1/2, etc.)
- **Input Validation**: Real-time error checking
- **Scrollable Views**: For long content (tree visualizations, node lists)
- **Context-aware Help**: Different help text per screen
- **Consistent Navigation**: ESC always returns to menu

### Interactive Elements
- Text input with cursor
- Scrollable viewports with j/k navigation
- Tree visualization with Unicode box-drawing characters
- Emoji indicators for different node types

The actual TUI uses the bubbletea framework which provides:
- Smooth rendering
- Color support via lipgloss
- Responsive layout
- Keyboard event handling
- Alt screen mode (preserves terminal state)
