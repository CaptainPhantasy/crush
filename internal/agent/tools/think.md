Explicit reasoning step that does not consume the action/tool-call budget. Use this to think through complex problems, plan approaches, or reason about tradeoffs before committing to tool calls.

The think tool returns a confirmation that the thought was recorded. The model's reasoning is preserved in the conversation for context but does not count as a tool use.

**When to use:**
- Before multi-step implementation sequences
- When evaluating tradeoffs between approaches
- Before refactoring to plan the minimal-change path
- When debugging to organize hypotheses before testing
- Any time pure reasoning is needed without side effects

**Parameters:**
- `thought` (required): The reasoning content — analysis, hypothesis, plan, or tradeoff evaluation.
