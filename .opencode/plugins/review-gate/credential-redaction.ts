const COOKIE_HEADER = /(^[ \t]*(?:set-)?cookie[ \t]*:[ \t]*)[^\s=;]+=[^\r\n]*/gim;
const AUTHORIZATION_HEADER = /(^[ \t]*(?:proxy-)?authorization[ \t]*:[ \t]*)([^\r\n]+)/gim;
const AUTH_SCHEME = /^(?:token|bearer|basic|digest|apikey|negotiate|oauth)\s+|^\S+\s+[\w-]+\s*=/i;
const AUTH_TOKEN =
  /^(?:\S+\s+)?(?:[a-z]{24,}|[a-z]+={1,2}|[a-z]*(?:[\d_+~/-]|\.\w)[\w.+~/-]*=*)\s*$/i;
const INLINE_COOKIE = /(\bcookie[ \t]*:[ \t]*)(?=[^\s=;]+=)[^"'`\r\n]*/gi;
const INLINE_AUTHORIZATION = /(\bauthorization[ \t]*:[ \t]*)([^"'`\r\n]+)/gi;
const HEADER_FIELD = /(?:cookie|authorization)(?:["']\s*:|\s*=)\s*/;
const CREDENTIAL_FIELD =
  /(?:password|passwd|passphrase|secret|token|api[ _-]?key|access[_-]?key|signature|\u043f\u0430\u0440\u043e\u043b\u044c|\u0442\u043e\u043a\u0435\u043d)["']?\s*[:=]\s*/;
const CREDENTIAL_OPTION = /(?:^|\s)(?:--(?:password|token|api-key|secret|user)|-u)(?:\s+|=)/;
const CREDENTIAL_VALUE = /"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^\s,;]+/;
const CREDENTIAL = new RegExp(
  `(${HEADER_FIELD.source}|${CREDENTIAL_FIELD.source}|${CREDENTIAL_OPTION.source})(?:${CREDENTIAL_VALUE.source})`,
  "gi",
);

function redactAuthorization(line: string, header: string, value: string): string {
  return AUTH_SCHEME.test(value) || AUTH_TOKEN.test(value) ? `${header}[redacted]` : line;
}

export function redactConversationText(text: string): string {
  return text
    .replace(
      /-----BEGIN [\w ]*PRIVATE KEY-----[\s\S]*?(?:-----END [\w ]*PRIVATE KEY-----|$)/gi,
      "[redacted]",
    )
    .replace(COOKIE_HEADER, "$1[redacted]")
    .replace(INLINE_COOKIE, "$1[redacted]")
    .replace(AUTHORIZATION_HEADER, redactAuthorization)
    .replace(INLINE_AUTHORIZATION, redactAuthorization)
    .replace(/:\/\/[^\s/]+@/g, "://[redacted]@")
    .replace(CREDENTIAL, "$1[redacted]")
    .replace(/(\bbearer\s+)[\w.+/=-]+|(\bbasic\s+)[\w+/=]{16,}/gi, "$1$2[redacted]")
    .replace(
      /\b(?:gh[pousr]_|github_pat_|glpat-|sk-|xox[baprs]-|AKIA|ASIA)[\w-]{12,}/g,
      "[redacted]",
    )
    .replace(/\beyJ[\w-]+\.[\w-]+\.[\w-]+/g, "[redacted]");
}
