import { readSchemaFile, validateReviewAnswer } from "./prompts.ts";
import type { ModelRef, ReviewGateContext, ReviewSubmission } from "./types.ts";

export const REVIEWER_AGENT = "reviewer";
export const REVIEWER_SESSION_MARKER = "databasusReviewGate";
export const REVIEWER_ERROR_PREFIX = "The automatic reviewer (opencode) could not run:";
export const QUICK_TIMEOUT_MS = 540_000;
export const FULL_TIMEOUT_MS = 1_800_000;

export class ReviewerSessionTracker {
  private readonly activeSessions = new Set<string>();
  private readonly submissions = new Map<string, ReviewSubmission>();

  recordSubmission(sessionID: string, submission: ReviewSubmission): void {
    this.submissions.set(sessionID, submission);
  }

  isReviewerSession(sessionID: string): boolean {
    return this.activeSessions.has(sessionID);
  }

  async runReviewer(options: {
    ctx: ReviewGateContext;
    pluginDir: string;
    prompt: string;
    model: ModelRef;
    schemaFile: string;
    timeoutMs: number;
    title: string;
  }): Promise<Record<string, unknown>> {
    const schema = await readSchemaFile(options.pluginDir, options.schemaFile);
    const child = await options.ctx.session.create({
      title: options.title,
      agent: REVIEWER_AGENT,
      model: options.model,
      metadata: { [REVIEWER_SESSION_MARKER]: true },
    });
    this.activeSessions.add(child.id);

    let timer: ReturnType<typeof setTimeout> | undefined;

    try {
      await options.ctx.session.switchAgent({ sessionID: child.id, agent: REVIEWER_AGENT });
      await options.ctx.session.switchModel({ sessionID: child.id, model: options.model });
      await options.ctx.session.prompt({ sessionID: child.id, text: options.prompt });

      const waitPromise = options.ctx.session.wait({ sessionID: child.id });
      const timeoutPromise = new Promise<never>((_resolve, reject) => {
        timer = setTimeout(() => {
          reject(new Error(`reviewer timed out after ${Math.round(options.timeoutMs / 1000)}s`));
        }, options.timeoutMs);
      });

      await Promise.race([waitPromise, timeoutPromise]);

      const submission = this.submissions.get(child.id);
      if (!submission) {
        throw new Error("the reviewer finished without calling submit_review");
      }

      validateReviewAnswer(submission, schema);

      return submission as unknown as Record<string, unknown>;
    } catch (error: unknown) {
      await options.ctx.session.interrupt({ sessionID: child.id }).catch(() => {});
      throw error;
    } finally {
      if (timer) {
        clearTimeout(timer);
      }

      this.submissions.delete(child.id);
      this.activeSessions.delete(child.id);
      await options.ctx.session.remove({ sessionID: child.id }).catch(() => {});
    }
  }

  async cleanupAll(ctx: ReviewGateContext): Promise<void> {
    const ids = [...this.activeSessions];
    this.activeSessions.clear();
    this.submissions.clear();

    await Promise.all(
      ids.map(async (sessionID) => {
        await ctx.session.interrupt({ sessionID }).catch(() => {});
        await ctx.session.remove({ sessionID }).catch(() => {});
      }),
    );
  }

  async cleanupOrphanedSessions(ctx: ReviewGateContext): Promise<number> {
    let removed = 0;
    let cursor: string | undefined;

    for (let pageIndex = 0; pageIndex < 20; pageIndex += 1) {
      const page = await ctx.session.list({
        directory: ctx.location.directory,
        limit: 100,
        ...(cursor ? { cursor } : {}),
      });

      const orphans = page.data.filter(
        (session) =>
          session.metadata?.[REVIEWER_SESSION_MARKER] === true &&
          !this.activeSessions.has(session.id),
      );

      await Promise.all(
        orphans.map(async (session) => {
          await ctx.session.interrupt({ sessionID: session.id }).catch(() => {});
          await ctx.session.remove({ sessionID: session.id }).catch(() => {});
          removed += 1;
        }),
      );

      if (!page.cursor.next) {
        break;
      }

      cursor = page.cursor.next;
    }

    return removed;
  }
}

export function describeReviewerError(error: unknown): string {
  const raw = error instanceof Error ? error.message : String(error);
  const message = raw.trim().slice(-1200) || "unknown reviewer error";

  return `${REVIEWER_ERROR_PREFIX} ${message}`;
}
