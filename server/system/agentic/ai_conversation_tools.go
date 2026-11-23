package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Conversation tools: what was asked of an agent and what it did, as the
// agent editor's History shows it.
//
// This file holds declarations only. Implementations are in
// ai_conversation_handler.go.

func (h *aiConversationHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_ai_conversation_lookup",
			mcp.WithDescription(
				"Read the stored conversations of an agent, to see what it was asked, which tools it called with what, "+
					"what came back and what it answered. With 'aiConversation', returns that conversation's messages in "+
					"order, 'messageLimit' at a time from 'fromMessage'; 'nextMessage' is where the next page starts. Each "+
					"message has its 'role' (user, assistant, tool, context), 'content', and for a tool step 'toolCalls' "+
					"(name and arguments) or 'toolResults' (result or error). The system prompt is not returned. Without "+
					"'aiConversation', lists conversations, newest first, narrowed by 'agent', 'mine' or 'startedBy'. A "+
					"caller without the right to read other people's conversations gets only the ones they started; "+
					"system_agent_exec returns the 'conversationID' of the run it made. A long conversation can exceed the "+
					"result size limit: lower 'messageLimit'.",
			),
			mcp.WithString("aiConversation", mcp.Description("Conversation ID, to read its messages. Omit to list conversations.")),
			mcp.WithString("agent", mcp.Description("List only this agent's conversations: its ID or handle.")),
			mcp.WithBoolean("mine", mcp.Description("true lists only the conversations the caller started.")),
			mcp.WithString("startedBy", mcp.Description("List only the conversations this user started: a user ID. Not with 'mine'.")),
			mcp.WithString("query", mcp.Description("List only conversations whose title matches.")),
			mcp.WithNumber("fromMessage", mcp.Description("With 'aiConversation': the first message to return, counted from 0. Default 0.")),
			mcp.WithNumber("messageLimit", mcp.Description("With 'aiConversation': how many messages to return. Default 30, at most 100.")),
			mcp.WithNumber("limit", mcp.Description("Conversations per page when listing. Default 50, at most 200.")),
			mcp.WithString("pageCursor", mcp.Description("The nextPageCursor of the previous page, when listing.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Read agent conversations",
		h.lookup,
	)
}
