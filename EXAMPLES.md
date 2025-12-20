# go-argmap Examples

This document provides practical examples of using go-argmap for various argument mapping scenarios.

## Example 1: Simple Claim with Support

### Scenario
You want to argue that "Exercise is beneficial for health" with supporting evidence.

### Steps
1. Add claim: `C1` - "Exercise is beneficial for health"
2. Add premise: `P1` - "Exercise strengthens the cardiovascular system"
3. Add premise: `P2` - "Exercise improves mental well-being"
4. Link premises to claim

### Resulting JSON
```json
{
  "nodes": {
    "C1": {
      "id": "C1",
      "type": "claim",
      "content": "Exercise is beneficial for health",
      "supported_by": ["P1", "P2"],
      "objected_by": []
    },
    "P1": {
      "id": "P1",
      "type": "premise",
      "content": "Exercise strengthens the cardiovascular system",
      "supported_by": [],
      "objected_by": []
    },
    "P2": {
      "id": "P2",
      "type": "premise",
      "content": "Exercise improves mental well-being",
      "supported_by": [],
      "objected_by": []
    }
  }
}
```

### Tree Visualization
```
[claim] C1: Exercise is beneficial for health
├── ✓ Support: 
│   [premise] P1: Exercise strengthens the cardiovascular system
└── ✓ Support: 
    [premise] P2: Exercise improves mental well-being
```

## Example 2: Claim with Objection and Counter-Objection

### Scenario
A claim with an objection that is itself countered.

### Structure
- Claim: "Remote work increases productivity"
- Premise: "Employees report higher focus when working from home"
- Objection: "Collaboration suffers in remote settings"
- Counter-support to objection: "Modern tools enable effective virtual collaboration"

### Tree Visualization
```
[claim] C1: Remote work increases productivity
├── ✓ Support: 
│   [premise] P1: Employees report higher focus when working from home
└── ✗ Objection: 
    [objection] O1: Collaboration suffers in remote settings
    └── ✓ Support: 
        [support] S1: Modern tools enable effective virtual collaboration
```

## Example 3: Complex Nested Argument

### Scenario
The included `example_climate.json` demonstrates a complex argument structure.

### Structure
```
Claim: "Climate change is caused by human activity"
├── Supported by:
│   ├── Premise P1: "CO2 levels have increased by 50% since industrial revolution"
│   └── Premise P2: "Global temperature correlates with CO2 levels"
│       └── Supported by:
│           └── Support S1: "Ice core data shows this correlation over 800,000 years"
└── Objected by:
    └── Objection O1: "Natural climate cycles could explain the warming"
```

### Key Features
- Multi-level support chain (P2 → S1)
- Both support and objection on main claim
- Demonstrates real-world argumentation

## Example 4: Detecting Circular Reasoning

### Invalid Scenario (Would be Rejected)
```
P1: "A is true because B is true"
P2: "B is true because C is true"  
P3: "C is true because A is true"  ← Creates cycle!
```

When trying to create this structure:
1. Add P1, P2, P3 as premises
2. Link: A supports B (P1 → P2)
3. Link: B supports C (P2 → P3)
4. Try to link: C supports A (P3 → P1)
   
**Result**: ❌ Error: "adding this support would create circular reasoning"

### Detection Output
```
⚠ Found 1 circular reasoning pattern(s):

Cycle 1: P1 → P2 → P3 → P1

Circular reasoning undermines logical validity.
```

## Example 5: Debate Structure

### Scenario
Modeling a debate with pro and con arguments.

### Pro Argument
```
Claim: "Universal healthcare should be implemented"
├── Premise: "Healthcare is a human right"
├── Premise: "Universal systems reduce overall costs"
│   └── Support: "Studies from 30+ countries show cost savings"
└── Objection: "Would increase taxes significantly"
    └── Support: "Tax increases offset by eliminating insurance premiums"
```

### Con Argument (Separate Claim)
```
Claim: "Universal healthcare is not feasible"
├── Premise: "Current infrastructure cannot support it"
├── Premise: "Quality of care would decline"
└── Objection: "Other countries successfully implement it"
```

## Example 6: Scientific Hypothesis

### Scenario
Mapping a scientific argument with evidence.

```
Claim: "Dark matter exists"
├── Premise: "Galaxy rotation curves don't match visible matter"
│   └── Support: "Vera Rubin's observations (1970s)"
├── Premise: "Gravitational lensing shows invisible mass"
│   └── Support: "Bullet Cluster observations"
├── Premise: "CMB measurements require dark matter"
│   └── Support: "Planck satellite data (2013)"
└── Objection: "MOND theory could explain observations"
    └── Support: "Alternative gravity theories under development"
```

## Example 7: Philosophical Argument

### Scenario
Deductive reasoning structure.

```
Claim: "All humans are mortal"
├── Premise: "Socrates is human"
└── Support: "Historical records confirm Socrates was human"

Claim: "Socrates is mortal" (follows from above)
├── Supported by: Link to "All humans are mortal"
└── Supported by: Link to "Socrates is human"
```

## Usage Patterns

### Building Arguments Incrementally
1. Start with the main claim
2. Add immediate supporting premises
3. Add objections to strengthen by addressing them
4. Add deeper support layers
5. Regularly check for circular reasoning
6. Visualize tree to verify structure

### Analyzing Existing Arguments
1. Load an argument map
2. Use "List All Nodes" to see all components
3. Use "Visualize Tree" from different root nodes
4. Check for circular reasoning
5. Identify weak points (unsupported claims)
6. Add missing objections for balance

### Collaborative Argumentation
1. Save argument map to JSON
2. Share file with collaborators
3. Each person can load and extend
4. Merge different perspectives
5. Resolve conflicts and duplicates

## Tips for Effective Argument Mapping

1. **Start Simple**: Begin with one claim and basic support
2. **Use Clear IDs**: Use prefixes (C1, P1, O1, S1) for easy identification
3. **Be Specific**: Write precise, atomic statements
4. **Balance Views**: Include both support and objections
5. **Check Logic**: Regularly use circular reasoning detection
6. **Save Often**: Export to JSON to preserve work
7. **Visualize Frequently**: Tree view helps spot issues

## Common Patterns

### Pattern 1: Thesis Defense
```
Main Claim
├── Premise 1
│   └── Evidence
├── Premise 2
│   └── Evidence
└── Address Objection
    └── Counter-evidence
```

### Pattern 2: Comparative Analysis
```
Option A is better than Option B
├── Advantage 1 of A
├── Advantage 2 of A
├── Disadvantage of B
└── Objection: "But B has feature X"
    └── Counter: "A has equivalent feature Y"
```

### Pattern 3: Causal Chain
```
A causes B
├── Mechanism explanation
└── Evidence
    └── Supporting data

B causes C (chain continues)
```

## Converting Text Arguments to Maps

### Original Text
"Renewable energy is essential. Fossil fuels cause climate change. Solar and wind are now cost-competitive. Critics say renewables are unreliable, but battery technology is improving."

### Mapped Structure
```
C1: "Renewable energy is essential"
├── P1: "Fossil fuels cause climate change"
├── P2: "Solar and wind are cost-competitive"
└── O1: "Renewables are unreliable"
    └── S1: "Battery technology is improving"
```

This demonstrates converting prose into structured logical form for better analysis.
