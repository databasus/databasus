import { Readable } from "node:stream";
import { spec } from "node:test/reporters";

export default async function* report(events) {
  const isOffline = process.env.npm_lifecycle_event === "test:offline";
  let hasExecuted = false;

  function checkCase(event) {
    const { type, data } = event;
    if (isOffline && type === "test:pass" && !data.skip && !data.todo) {
      hasExecuted ||= data.name.startsWith("offline restore ");
    }

    // Only per-file counts exclude the synthetic pass Node emits for an empty file.
    if (!isOffline && type === "test:summary" && data.file) {
      hasExecuted ||= data.counts.passed > 0;
    }

    return event;
  }

  yield* Readable.from(events).map(checkCase).pipe(new spec());

  if (!hasExecuted && !process.exitCode) {
    yield "No applicable Desktop test ran\n";
    process.exitCode = 1;
  }
}
