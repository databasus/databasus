import path from "node:path";

export const USER_API_CONTRACT = "backend/api/openapi.yaml";

const CODE_DIRS = [
  "backend/",
  "desktop/",
  "frontend/src/",
  "frontend/browser/",
  "website/",
  ".opencode/plugins/",
] as const;

const CODE_SUFFIXES = [".go", ".ts", ".tsx", ".cjs", ".mjs"] as const;
const FRONTEND_SOURCE_DIR = "frontend/src/";
const INTERFACE_DICTIONARIES_DIR = "frontend/src/shared/i18n/locales/";
const PLUGIN_PROMPTS_DIR = ".opencode/plugins/review-gate/prompts";

export function isReviewedPath(relativePath: string): boolean {
  const fileName = path.posix.basename(relativePath);

  return relativePath !== USER_API_CONTRACT && !fileName.includes(".gen.");
}

export function getReviewedPaths(paths: Iterable<string>): string[] {
  const result: string[] = [];

  for (const item of paths) {
    if (isReviewedPath(item)) {
      result.push(item);
    }
  }

  return result;
}

export function isCodePath(relativePath: string): boolean {
  return (
    isReviewedPath(relativePath) &&
    CODE_DIRS.some((dir) => relativePath.startsWith(dir)) &&
    CODE_SUFFIXES.some((suffix) => relativePath.endsWith(suffix))
  );
}

export function isDocumentationPath(relativePath: string): boolean {
  if (!relativePath.endsWith(".md") || relativePath.startsWith("openspec/")) {
    return false;
  }

  const parts = relativePath.split("/");
  if (parts.includes("generated") || relativePath.startsWith(".agents/skills/openspec-")) {
    return false;
  }

  const fileName = path.posix.basename(relativePath);
  const parentDir = path.posix.dirname(relativePath);

  return (
    relativePath.startsWith("docs/") ||
    relativePath.startsWith(".agents/skills/") ||
    fileName === "AGENTS.md" ||
    fileName === "README.md" ||
    fileName.startsWith("README.") ||
    (parentDir === PLUGIN_PROMPTS_DIR && fileName.endsWith("-prompt.md"))
  );
}

export function isInterfacePath(relativePath: string): boolean {
  if (!relativePath.startsWith(FRONTEND_SOURCE_DIR)) {
    return false;
  }

  if (relativePath.startsWith(INTERFACE_DICTIONARIES_DIR)) {
    return true;
  }

  const fileName = path.posix.basename(relativePath);

  return (
    fileName.endsWith(".css") ||
    (fileName.endsWith(".tsx") &&
      !fileName.endsWith(".test.tsx") &&
      !fileName.endsWith(".fixture.tsx"))
  );
}

export function getUnreviewedFilesNote(): string {
  return (
    "Never inspect or report `*.gen.*`, `backend/api/openapi.yaml`. " +
    "Use `review_diff` for git diff and status of listed paths, and read untracked files directly."
  );
}
