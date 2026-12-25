# Roadmap

| Version | Capabilities | Deliverable |
| ------- | ------------ | ----------- |
| v0.1 *(active)* | Model client, streaming, REPL, conversation history | LLM CLI |
| v0.2 | Tool calling, tool registry, agent loop | Minimal agent |
| v0.3 | Shell execution, file operations, workspace, basic execution permissions and limits | Coding agent |
| v0.4 | Persistent sessions, context management, compaction | Stateful agent |
| v0.5 | Permissions, approvals, lifecycle control, sandboxing | Controlled agent harness |
| v0.6 | Skills, hooks, MCP, agent configuration | Extensible agent harness |
| v0.7 | Subagents, delegation, parallel execution | Multi-agent system |
| v0.8 | Checkpointing, retries, interruption, recovery | Durable agent runtime |
| v0.9 | Client-server API, IPC, background execution | Agent service |
| v0.10 | TUI, desktop, and other client integrations | Multi-client agent system |

## v0.1: Usable LLM CLI

**Goal:** A usable, provider-independent terminal chatbot.

| Step | Feature |
| ---- | ------- |
| 1 | OpenAI-compatible model client |
| 2 | Configurable endpoint, credentials, and model |
| 3 | Non-streaming completion |
| 4 | Streaming completion (SSE) |
| 5 | Reasoning output, where supported |
| 6 | Cancellation and error handling |
| 7 | CLI arguments and stdin support |
| 8 | Token usage and execution statistics |
| 9 | Interactive mode (REPL) |
| 10 | In-memory conversation history |
| 11 | Compatibility and integration testing |
