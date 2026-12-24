import assert from "node:assert/strict";
import test from "node:test";
import { getReviewConversation } from "../conversation.ts";
import type { SdkSessionMessage } from "../types.ts";

const checkpoint: SdkSessionMessage = {
  id: "checkpoint",
  type: "compaction",
  reason: "auto",
  status: "completed",
  time: { created: 1 },
  summary: "Private summary",
};
const request: SdkSessionMessage = {
  id: "request",
  type: "user",
  time: { created: 2 },
  text: "Write it",
};
const source = {
  root: process.cwd(),
  sessionID: "original",
  messages: [checkpoint, request],
  byteLimit: 1024,
};

test("keeps decisions across history pages without exposing private parts or repeating the active turn", async () => {
  const suggestion: SdkSessionMessage = {
    id: "suggestion",
    type: "assistant",
    time: { created: 0 },
    agent: "build",
    model: { providerID: "acme", id: "model" },
    content: [
      { type: "text", text: "Restart?" },
      { type: "reasoning", text: "Private reasoning" },
      {
        type: "tool",
        id: "call",
        name: "read",
        time: { created: 0 },
        state: { status: "running", input: { path: "Private input" }, metadata: {} },
      },
    ],
  };

  const discussion = await getReviewConversation(source, async ({ sessionID }, cursor) => {
    assert.equal(sessionID, "original");

    if (!cursor) return { data: [suggestion], cursor: { next: "page2" } };

    assert.equal(cursor, "page2");

    return {
      data: [
        { ...request, id: "decision", text: "No" },
        { ...request, id: "sensitive", text: "Authorization: Bearer private-value" },
        checkpoint,
        request,
      ],
      cursor: {},
    };
  });

  assert.deepEqual(
    discussion.split("\n").map((line) => JSON.parse(line)),
    [
      { role: "assistant", text: "Restart?" },
      { role: "user", text: "No" },
      { role: "user", text: "Authorization: [redacted]" },
      { role: "user", text: "Write it" },
    ],
  );
});

test("marks missing or oversized history and retains the latest decision", async () => {
  const unavailable = await getReviewConversation(source, async () => {
    throw new Error("Private server response");
  });

  assert.match(unavailable, /incomplete session history.*\n.*Write it/);
  assert.doesNotMatch(unavailable, /Private/);

  const oversized = await getReviewConversation(source, async () => ({
    data: [{ ...request, text: "\u00e9".repeat(600) }, checkpoint],
    cursor: {},
  }));

  assert.match(oversized, /review context limit.*\n.*Write it/);
  assert.doesNotMatch(oversized, /\u00e9/);
});
