# Floyd CREATIVE Mode

**Trigger:** `CREATIVE <task>`
**Purpose:** Greenfield and refactor ideation — produces 3+ genuinely orthogonal architectural options instead of a single default answer.

---

## Query → API Path

```mermaid
flowchart TD
    A["CLI argv\nmain.go:23 → cmd.Execute()"] --> B
    B["Cobra dispatch\ninternal/cmd/root.go:59 → runCmd\ninternal/cmd/run.go:62 RunE"] --> C
    C["Prompt assembly\ninternal/cmd/run.go:76 strings.Join(args)\n+ MaybePrependStdin"] --> D
    D["Session init\ninternal/cmd/run.go:231 resolveSession()\n→ c.SendMessage()"] --> E
    E["Coordinator.Run()\ninternal/agent/coordinator.go:151\n→ mergeCallOptions() line 183"] --> F
    F["SessionAgent.Run()\ninternal/agent/agent.go:160\n→ fantasy.NewAgent() line 205"] --> G
    G["fantasy.Agent.Stream()\ninternal/agent/agent.go:260\nAgentStreamCall{Temperature, TopP, ...}"] --> H
    H["Provider HTTP/SDK dispatch\ncharm.land/fantasy providers/*\n(anthropic/openai/google/bedrock)\nHTTP POST → provider API"] --> I
    I["Response streaming\ninternal/agent/agent.go:356 OnTextDelta\n→ messages.Update() → pubsub\n→ render to stdout/TUI"]
```

---

## Config Block

```json
// /Volumes/Storage/Floyd-Fork/crush.json lines 3-11
{
  "models": {
    "large": {
      "model": "<your-model-id>",
      "provider": "<your-provider-id>",
      "temperature": 0.85,
      "top_p": 0.95,
      "reasoning_effort": "medium"
    }
  }
}
```

**Rationale for high temperature in CREATIVE mode:**

- `temperature=0.85` raises sampling entropy above the deterministic/production range (0.0–0.5). This is deliberate: CREATIVE mode requires genuinely distinct options, not paraphrases of the most probable answer. Higher temperature biases the model away from its mode (greedy) and toward the long tail of its probability distribution — which is where non-obvious architectural alternatives live.
- `top_p=0.95` keeps nucleus sampling wide (95% probability mass), complementing the temperature lift without admitting incoherent tokens at the extreme tail.
- `reasoning_effort=medium` engages structured chain-of-thought without the latency cost of `high`. Sufficient for ideation depth; `high` would be overkill and slower for an interactive exploration session.
- The tradeoff: higher temperature increases variance. Options may be less tightly scoped than at temp=0.3. The CREATIVE overlay's explicit structure (restate → matrix → orthogonal → rank → recommend → kill-switch) compensates by forcing discipline onto the output regardless of sampling randomness.

Config fields are read at:
- `internal/config/config.go:82-83` — `Temperature *float64`, `TopP *float64`
- `internal/config/config.go:75` — `ReasoningEffort string`
- Consumed in `internal/agent/coordinator.go:385-393` — `mergeCallOptions()`
- Passed into `internal/agent/agent.go:260-270` — `AgentStreamCall{Temperature, TopP, ...}`

---

## Adjacent-Mode Shift Flags

When the task no longer fits CREATIVE mode, shift to the appropriate mode:

| Mode | Trigger keyword | When to shift |
|---|---|---|
| KICKOFF | `KICKOFF <project>` | Net-new greenfield project bootstrap — scaffolding, stack decisions, repo init |
| COMPLEX | `COMPLEX <task>` | Multi-file, multi-service implementation requiring deep planning before code |
| STABILITY | `STABILITY <issue>` | Production incident or reliability regression — diagnosis and safe remediation |
| 10X POWER | `10X POWER <task>` | Maximum throughput, parallelism, and autonomy; agent self-directs without check-ins |
| SURGICAL | `SURGICAL <change>` | Minimal-blast-radius targeted edit — one function, one file, zero collateral |
| FORENSIC | `FORENSIC <symptom>` | Root-cause investigation of an existing bug or behavioral anomaly |

---

## File Citations

| Artifact | Path | Key lines |
|---|---|---|
| System prompt template | `/Volumes/Storage/Floyd-Fork/internal/agent/templates/coder.md.tpl` | 368 (CREATIVE overlay start) |
| CREATIVE overlay end / LSP section start | `/Volumes/Storage/Floyd-Fork/internal/agent/templates/coder.md.tpl` | 395 |
| Model/config schema | `/Volumes/Storage/Floyd-Fork/internal/config/config.go` | 66-90 (SelectedModel struct) |
| Temperature/TopP consumption | `/Volumes/Storage/Floyd-Fork/internal/agent/coordinator.go` | 183, 385-393 |
| AgentStreamCall dispatch | `/Volumes/Storage/Floyd-Fork/internal/agent/agent.go` | 260-270 |
| CLI entry point | `/Volumes/Storage/Floyd-Fork/main.go` | 23 (cmd.Execute) |
| CLI run command | `/Volumes/Storage/Floyd-Fork/internal/cmd/run.go` | 62 (RunE) |
| Active config file | `/Volumes/Storage/Floyd-Fork/crush.json` | 3-11 (models block) |
