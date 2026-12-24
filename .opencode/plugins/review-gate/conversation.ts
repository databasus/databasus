import { redactConversationText } from "./credential-redaction.ts";
import { runViaMise } from "./mise-runner.ts";
import type { SdkSessionMessage } from "./types.ts";

const OMITTED = "[Earlier messages omitted: review context limit]";
const UNAVAILABLE = "[Earlier messages unavailable: incomplete session history]";

export function getPublicText(message: SdkSessionMessage): string {
  if (message.type === "user") return redactConversationText(message.text);

  if (message.type !== "assistant") return "";

  const text = message.content
    .filter((part) => part.type === "text")
    .map((part) => part.text)
    .join("\n")
    .trim();

  return redactConversationText(text);
}

interface HistoryPage {
  data: SdkSessionMessage[];
  cursor: { next?: string | null };
}

interface ConversationSource {
  root: string;
  sessionID: string;
  messages: readonly SdkSessionMessage[];
  byteLimit: number;
}

// The plugin SDK exposes only the active context. The local API also lists pre-compaction messages.
async function getHistoryPage(source: ConversationSource, cursor?: string): Promise<HistoryPage> {
  const page = cursor ? `cursor=${encodeURIComponent(cursor)}` : "order=asc";
  const url = `/api/session/${encodeURIComponent(source.sessionID)}/message?limit=100&${page}`;
  const result = await runViaMise(source.root, ["opencode", "api", "get", url], 15_000);
  if (result.exitCode !== 0) throw new Error("Session history unavailable");
  return JSON.parse(result.stdout);
}

export async function getReviewConversation(
  source: ConversationSource,
  readPage = getHistoryPage,
): Promise<string> {
  const lines: string[] = [];
  let bytes = 0;
  let notice = "";

  function append(message: SdkSessionMessage): void {
    const text = getPublicText(message);
    if (!text) return;

    const line = JSON.stringify({ role: message.type, text });
    lines.push(line);
    bytes += Buffer.byteLength(line) + 1;

    while (bytes > source.byteLimit && lines.length) {
      bytes -= Buffer.byteLength(lines.shift()!) + 1;
      notice = OMITTED;
    }
  }

  const checkpoint = source.messages.find((message) => message.type === "compaction");
  if (checkpoint) {
    try {
      let cursor: string | undefined;

      for (;;) {
        const page = await readPage(source, cursor);
        const boundary = page.data.findIndex((message) => message.id === checkpoint.id);
        const earlier = boundary === -1 ? page.data : page.data.slice(0, boundary);

        for (const message of earlier) {
          append(message);
        }

        if (boundary !== -1) break;

        if (!page.cursor.next || page.cursor.next === cursor) {
          throw new Error("Missing session checkpoint");
        }

        cursor = page.cursor.next;
      }
    } catch {
      lines.length = 0;
      bytes = 0;
      notice = UNAVAILABLE;
    }
  }

  for (const message of source.messages) append(message);

  return [notice, ...lines].filter(Boolean).join("\n");
}
