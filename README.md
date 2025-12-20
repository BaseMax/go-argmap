# go-argmap

A structured argument-mapping tool for reasoning and debate.

## Overview

`go-argmap` is a Terminal User Interface (TUI) application built in Go that helps you create, visualize, and analyze logical arguments. It allows you to:

- Create **claims**, **premises**, **objections**, and **supports**
- Build complex argument structures with relationships
- Visualize argument trees
- Detect circular reasoning (logical fallacies)
- Store and load argument maps in JSON or plain text format

## Features

- **Interactive TUI**: Clean, keyboard-driven interface using bubbletea
- **Argument Graph**: Build structured argument maps with nodes and relationships
- **Circular Reasoning Detection**: Automatically detects and prevents circular dependencies
- **Tree Visualization**: Render argument structures as trees
- **Persistence**: Save and load argument maps in JSON or plain text
- **Type Safety**: Enforces proper relationship types (e.g., only objections can object)

## Installation

### Prerequisites

- Go 1.18 or later

### Build from Source

```bash
git clone https://github.com/BaseMax/go-argmap.git
cd go-argmap
go build -o go-argmap .
```

## Usage

### Running the Application

```bash
./go-argmap
```

### Main Menu Options

1. **Add Claim** - Create a new claim (main argument statement)
2. **Add Premise** - Create a premise (supporting reason)
3. **Add Objection** - Create an objection (counter-argument)
4. **Add Support** - Create a supporting argument
5. **Visualize Argument Tree** - View the argument structure as a tree
6. **List All Nodes** - View all arguments organized by type
7. **Check for Circular Reasoning** - Detect logical fallacies
8. **Save to File** - Export argument map (JSON or text)
9. **Load from File** - Import a previously saved argument map

### Keyboard Controls

- **Number keys (1-9)**: Select menu options
- **Enter**: Submit input
- **ESC**: Return to main menu
- **Ctrl+C or Q**: Quit application (from main menu)
- **j/k or arrow keys**: Scroll in list views

## Example Workflow

### Creating an Argument

1. **Add a Claim**: Press `1`, enter ID (e.g., `C1`), then enter content: "Climate change is real"

2. **Add Supporting Premises**: Press `2`, enter ID (e.g., `P1`), content: "Global temperatures have risen by 1°C since 1880"
   - Link it to the claim by entering `C1` as the target

3. **Add an Objection**: Press `3`, enter ID (e.g., `O1`), content: "Temperature data may be unreliable"
   - Link it to the claim by entering `C1` as the target

4. **Visualize the Tree**: Press `5`, enter root node `C1` to see the argument structure

5. **Check for Circular Reasoning**: Press `7` to ensure logical validity

6. **Save Your Work**: Press `8`, enter filename (e.g., `climate_debate.json`)

### File Formats

#### JSON Format (`.json`)
```json
{
  "nodes": {
    "C1": {
      "id": "C1",
      "type": "claim",
      "content": "Climate change is real",
      "supported_by": ["P1"],
      "objected_by": ["O1"]
    },
    ...
  }
}
```

#### Text Format (`.txt`)
Human-readable plain text format with all nodes organized by type and relationships.

## Node Types

- **Claim**: The main assertion or conclusion being argued
- **Premise**: A reason or evidence supporting an argument
- **Objection**: A counter-argument or criticism
- **Support**: Additional supporting evidence or arguments

## Circular Reasoning Detection

The application automatically prevents and detects circular reasoning - a logical fallacy where an argument's conclusion is used as one of its premises. For example:

```
A supports B → B supports C → C supports A (CIRCULAR!)
```

When detected, the application will:
- Prevent you from creating circular relationships
- Show all circular patterns in the "Check for Circular Reasoning" view
- Mark circular references in tree visualizations

## Development

### Running Tests

```bash
go test -v
```

### Project Structure

- `main.go` - TUI application and user interface
- `argmap.go` - Core argument graph logic and algorithms
- `argmap_test.go` - Test suite

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## Author

BaseMax

## Acknowledgments

Built with the excellent Charm.sh TUI libraries.
