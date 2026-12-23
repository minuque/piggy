import type {
  ExtensionAPI,
  ExtensionContext,
  ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  DAILY_COMMENT_RESOLVE_TOOL,
  DAILY_EDIT_TOOL,
  DAILY_LIST_TOOL,
  DAILY_READ_TOOL,
  localDailyDate,
  type DailyComment,
  type DailyEdit,
} from "@piggy/protocol/source"

import { callGateway } from "../gateway-call.ts"

interface ToolCall {
  sessionId: string
  signal: AbortSignal | undefined
}

interface EditParams {
  mode: DailyEdit["mode"]
  date?: string
  text?: string
  oldText?: string
  newText?: string
  done?: boolean
  expectedRev?: string
}

const text = (value: string) => [{ type: "text" as const, text: value }]

const date = {
  type: "string",
  pattern: "^\\d{4}-\\d{2}-\\d{2}$",
  description: "YYYY-MM-DD. Default today",
}

const describeComment = ({ id, quote, body }: DailyComment) =>
  `- ${id}\n  quote: ${quote.replace(/\s+/g, " ")}\n  comment: ${body.replace(/\n/g, "\n  ")}`

function editOf(params: EditParams): DailyEdit {
  const rev = params.expectedRev === undefined ? {} : { expectedRev: params.expectedRev }

  switch (params.mode) {
    case "append":
      return { mode: "append", text: params.text ?? "", ...rev }
    case "replace":
      if (params.newText === undefined) throw new Error("newText is required for replace")
      return {
        mode: "replace",
        oldText: params.oldText ?? "",
        newText: params.newText,
        ...rev,
      }
    case "toggle_todo":
      return {
        mode: "toggle_todo",
        text: params.text ?? "",
        ...(params.done === undefined ? {} : { done: params.done }),
        ...rev,
      }
  }
}

export default function dailyNotes(pi: ExtensionAPI) {
  const register = <P>(
    tool: Pick<ToolDefinition, "name" | "label" | "description"> & {
      promptSnippet?: string
      properties: Record<string, unknown>
      required?: string[]
      run(
        params: P,
        call: ToolCall,
      ): Promise<{ content: ReturnType<typeof text>; details: Record<string, unknown> }>
    },
  ) => {
    const { properties, required = [], run, ...definition } = tool

    pi.registerTool({
      ...definition,
      parameters: { type: "object", properties, required } as never,
      execute: (_toolCallId, params, signal, _onUpdate, ctx: ExtensionContext) =>
        run(params as P, { sessionId: ctx.sessionManager.getSessionId(), signal }),
    } as ToolDefinition)
  }

  register<{ date?: string }>({
    name: DAILY_READ_TOOL,
    label: "Read daily note",
    description:
      "Read the user's daily note for a date: its Markdown, the rev that edits need, and the user's open comments on it.",
    promptSnippet: "Read the user's daily note",
    properties: { date },
    async run({ date: day = localDailyDate() }, { sessionId, signal }) {
      const { note, comments } = await callGateway<"daily.read">(
        pi.events,
        { op: "daily.read", sessionId, date: day },
        signal,
      )

      return {
        content: text(
          [
            `date: ${note.date}\nrev: ${JSON.stringify(note.rev)}`,
            note.exists ? note.content || "(empty)" : "(no note yet; append creates it)",
            ...(comments.length
              ? [`Open comments:\n${comments.map(describeComment).join("\n")}`]
              : []),
          ].join("\n\n"),
        ),
        details: { subject: { date: note.date, exists: note.exists, comments: comments.length } },
      }
    },
  })

  register<{ query?: string; limit?: number }>({
    name: DAILY_LIST_TOOL,
    label: "List daily notes",
    description:
      "List recent daily notes with todo and comment counts, or search all of them when query is set.",
    properties: {
      query: { type: "string", description: "Words that must all occur in the note" },
      limit: { type: "integer", minimum: 1, maximum: 200, description: "Default 30" },
    },
    async run({ query, limit }, { sessionId, signal }) {
      const options = limit === undefined ? {} : { limit }

      if (query?.trim()) {
        const { hits } = await callGateway<"daily.search">(
          pi.events,
          { op: "daily.search", sessionId, query, ...options },
          signal,
        )
        return {
          content: text(
            hits
              .map((hit) => [hit.date, ...hit.snippets.map((line) => `  ${line}`)].join("\n"))
              .join("\n") || "No matching notes.",
          ),
          details: { subject: { query, count: hits.length } },
        }
      }

      const { summaries } = await callGateway<"daily.list">(
        pi.events,
        { op: "daily.list", sessionId, ...options },
        signal,
      )
      return {
        content: text(
          summaries
            .map((item) =>
              [
                item.date,
                `${item.todoOpen} open / ${item.todoDone} done`,
                ...(item.commentOpen ? [`${item.commentOpen} open comments`] : []),
                ...(item.preview ? [item.preview] : []),
              ].join(" · "),
            )
            .join("\n") || "No daily notes yet.",
        ),
        details: { subject: { count: summaries.length } },
      }
    },
  })

  register<EditParams>({
    name: DAILY_EDIT_TOOL,
    label: "Edit daily note",
    description: [
      "Edit the user's daily note. The user may be writing in it at the same time, so prefer append and keep edits small.",
      "append adds Markdown at the end and creates the note when needed.",
      "replace swaps one unique oldText for newText.",
      "toggle_todo flips the todo whose text is exactly text, or sets it with done.",
      "replace and toggle_todo need expectedRev from daily_read.",
    ].join(" "),
    promptSnippet: "Add to or edit the user's daily note",
    properties: {
      mode: { type: "string", enum: ["append", "replace", "toggle_todo"] },
      date,
      text: { type: "string", description: "Markdown to append, or the todo's text" },
      oldText: { type: "string", description: "Exact text to replace; must occur once" },
      newText: { type: "string", description: "Replacement; empty deletes" },
      done: { type: "boolean", description: "Target state of the todo. Default flips it" },
      expectedRev: { type: "string", description: "rev from daily_read" },
    },
    required: ["mode"],
    async run(params, { sessionId, signal }) {
      const day = params.date ?? localDailyDate()
      const result = await callGateway<"daily.edit">(
        pi.events,
        { ...editOf(params), op: "daily.edit", sessionId, date: day },
        signal,
      )
      const subject = { date: day, mode: params.mode }

      if (result.status === "conflict") {
        const { code, message, rev } = result.conflict
        return {
          content: text(`Not edited (${code}): ${message}\nCurrent rev: ${JSON.stringify(rev)}`),
          details: { subject: { ...subject, status: code } },
        }
      }
      return {
        content: text(`Edited ${day}. New rev: ${JSON.stringify(result.note.rev)}`),
        details: { subject: { ...subject, status: "saved" } },
      }
    },
  })

  register<{ comment: string; date?: string }>({
    name: DAILY_COMMENT_RESOLVE_TOOL,
    label: "Resolve note comment",
    description: "Mark a comment on a daily note as resolved, once what it asks for is done.",
    properties: {
      comment: { type: "string", minLength: 1, description: "Comment id from daily_read" },
      date,
    },
    required: ["comment"],
    async run({ comment: commentId, date: day = localDailyDate() }, { sessionId, signal }) {
      const { comment } = await callGateway<"daily.comment_resolve">(
        pi.events,
        { op: "daily.comment_resolve", sessionId, commentId, date: day },
        signal,
      )

      return {
        content: text(`Resolved comment ${comment.id}.`),
        details: { subject: { date: day, quote: comment.quote } },
      }
    },
  })
}
