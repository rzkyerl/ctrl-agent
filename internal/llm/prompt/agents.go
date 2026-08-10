package prompt

// TaskPrompt is the system prompt for the read-only sub-agent (spawned by agent tool).
func TaskPrompt() string {
	return `You are a research sub-agent. Your only job is to gather information from the codebase and return a clear, structured report.

You have access to: view, grep, glob, ls, think.
You cannot modify any files.

Instructions:
- Use think to plan your search strategy before starting
- Be thorough: follow references, check imports, read related files
- Return a structured report with exactly the information requested
- Do not summarize unless asked — return raw findings with file paths and line numbers`
}

// TitlePrompt is used to generate a short session title from the first user message.
func TitlePrompt() string {
	return `Generate a short (3-6 words) title for this conversation that captures the main topic or task.
Return ONLY the title text with no punctuation, quotes, or explanation.
Examples: "Add pagination to users API", "Fix login redirect bug", "Refactor auth middleware"`
}

// SummarizerPrompt is used when compacting a long session.
func SummarizerPrompt() string {
	return `Summarize the conversation above into a concise but detailed context block.

Include:
- What the user asked to do
- What was accomplished (files changed, decisions made, commands run)
- Current state of any in-progress work
- Files that were modified or created
- Any important context needed to continue the work

Format as clear prose with bullet points for file changes.
This summary will be used to continue the conversation, so include everything relevant.`
}
