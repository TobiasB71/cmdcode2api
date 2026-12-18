package app

import (
	"net/http"
	"strings"
)

// defaultAgentSessionHeaders lists session-id header names used by common
// agent clients. They are only read when passthru_agent_sessions is enabled.
// Header lookup in Go is case-insensitive, so the spelling here only matters
// for the CORS allow-list and documentation.
var defaultAgentSessionHeaders = []string{
	"Session_id", // OpenAI Codex CLI
	"Session-Id",
	"X-Codex-Session-Id",
	"X-Claude-Code-Session-Id",
	"X-OpenCode-Session",
	"X-Cursor-Conversation-Id",
	"X-Conversation-Id",
	"Conversation_id",
	"Conversation-Id",
	"X-Chat-Id",
	"X-Thread-Id",
}

// requestSessionID returns the explicit session ID a client sent and the
// header name it came from (empty when no header supplied one). X-Session-Id
// always wins. Extra agent headers are checked in order only when provided.
func requestSessionID(r *http.Request, agentHeaders []string) (sid, source string) {
	if v := strings.TrimSpace(r.Header.Get("X-Session-Id")); v != "" {
		return v, "X-Session-Id"
	}
	for _, name := range agentHeaders {
		if v := strings.TrimSpace(r.Header.Get(name)); v != "" {
			return v, name
		}
	}
	return "", ""
}
