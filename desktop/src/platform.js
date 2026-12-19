import { createRequire } from "node:module";

export const platform = createRequire(import.meta.url)(
  process.platform === "win32" ? "./platform/windows.js" : "./platform/linux.js",
);
