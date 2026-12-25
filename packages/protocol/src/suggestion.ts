export interface PromptSuggestion {
  id: string
  text: string
}

export interface SuggestionRequest {
  sessionId: string
  signal: AbortSignal
  respond(text: string): void
}

export const SUGGESTION_CHANNEL = "piggy:suggestion"
export const SUGGESTION_TEXT_MAX = 300

export interface SuggestionChannels {
  [SUGGESTION_CHANNEL]: SuggestionRequest
}
