export interface ParsedCurlRequest {
  method: string
  url: string
  headers: { key: string; value: string }[]
  body: string
}

/**
 * Tokenizes a shell command string (supporting single quotes, double quotes,
 * backslash escapes, and multiline `\` or PowerShell `` ` `` continuations).
 */
function tokenizeShell(input: string): string[] {
  const normalized = input
    .replace(/\\\r?\n/g, ' ')
    .replace(/`\r?\n/g, ' ')
    .trim()

  const tokens: string[] = []
  let current = ''
  let quote: "'" | '"' | null = null
  let hasToken = false

  for (let i = 0; i < normalized.length; i++) {
    const ch = normalized[i]

    if (quote === "'") {
      if (ch === "'") {
        quote = null
      } else {
        current += ch
      }
      hasToken = true
      continue
    }

    if (quote === '"') {
      if (ch === '\\' && i + 1 < normalized.length) {
        const next = normalized[i + 1]
        if (next === '"' || next === '\\' || next === '$' || next === '`') {
          current += next
          i++
          hasToken = true
          continue
        }
      }
      if (ch === '"') {
        quote = null
      } else {
        current += ch
      }
      hasToken = true
      continue
    }

    // Outside quotes
    if (/\s/.test(ch)) {
      if (hasToken) {
        tokens.push(current)
        current = ''
        hasToken = false
      }
      continue
    }

    if (ch === "'" || ch === '"') {
      quote = ch
      hasToken = true
      continue
    }

    if (ch === '\\' && i + 1 < normalized.length) {
      current += normalized[i + 1]
      i++
      hasToken = true
      continue
    }

    current += ch
    hasToken = true
  }

  if (hasToken) {
    tokens.push(current)
  }

  return tokens
}

/**
 * Parses a cURL command into Method, URL, Headers, and Body.
 */
export function parseCurl(command: string): ParsedCurlRequest {
  const tokens = tokenizeShell(command)
  if (tokens.length === 0) {
    throw new Error('请输入 cURL 命令')
  }

  let idx = 0
  if (tokens[0].toLowerCase() === 'curl' || tokens[0].toLowerCase() === 'curl.exe') {
    idx = 1
  }

  let method = ''
  let url = ''
  const headers: { key: string; value: string }[] = []
  const bodyParts: string[] = []

  for (; idx < tokens.length; idx++) {
    const tok = tokens[idx]

    if (tok === '-X' || tok === '--request') {
      if (idx + 1 < tokens.length) {
        method = tokens[++idx].toUpperCase()
      }
    } else if (tok.startsWith('-X') && tok.length > 2) {
      method = tok.slice(2).toUpperCase()
    } else if (tok === '-H' || tok === '--header') {
      if (idx + 1 < tokens.length) {
        const raw = tokens[++idx]
        const colon = raw.indexOf(':')
        if (colon > 0) {
          headers.push({
            key: raw.slice(0, colon).trim(),
            value: raw.slice(colon + 1).trim(),
          })
        }
      }
    } else if (
      tok === '-d' ||
      tok === '--data' ||
      tok === '--data-raw' ||
      tok === '--data-binary' ||
      tok === '--data-ascii' ||
      tok === '--data-urlencode'
    ) {
      if (idx + 1 < tokens.length) {
        bodyParts.push(tokens[++idx])
      }
    } else if (tok === '-u' || tok === '--user') {
      if (idx + 1 < tokens.length) {
        const creds = tokens[++idx]
        headers.push({
          key: 'Authorization',
          value: 'Basic ' + btoa(unescape(encodeURIComponent(creds))),
        })
      }
    } else if (tok === '-A' || tok === '--user-agent') {
      if (idx + 1 < tokens.length) {
        headers.push({ key: 'User-Agent', value: tokens[++idx] })
      }
    } else if (tok === '--url') {
      if (idx + 1 < tokens.length) {
        url = tokens[++idx]
      }
    } else if (tok === '-I' || tok === '--head') {
      method = 'HEAD'
    } else if (tok.startsWith('-')) {
      // Skip known value-taking flags we don't map directly
      if (
        ['-o', '--output', '-m', '--max-time', '--connect-timeout', '--resolve'].includes(tok) &&
        idx + 1 < tokens.length
      ) {
        idx++
      }
    } else if (!url) {
      url = tok
    }
  }

  if (!url) {
    throw new Error('未能从 cURL 命令中识别出请求 URL')
  }

  const body = bodyParts.join('&')
  if (!method) {
    method = body ? 'POST' : 'GET'
  }

  return { method, url, headers, body }
}

function shellEscapeSingle(val: string): string {
  return `'${val.replace(/'/g, `'\\''`)}'`
}

/**
 * Exports an HTTP request configuration as a formatted cURL command.
 */
export function exportCurl(req: ParsedCurlRequest): string {
  const lines: string[] = []
  const method = (req.method || 'GET').toUpperCase()
  lines.push(`curl -X ${method} ${shellEscapeSingle(req.url)}`)

  for (const h of req.headers) {
    if (h.key.trim()) {
      lines.push(`  -H ${shellEscapeSingle(`${h.key.trim()}: ${h.value}`)}`)
    }
  }

  if (req.body && method !== 'GET' && method !== 'HEAD') {
    lines.push(`  --data-raw ${shellEscapeSingle(req.body)}`)
  }

  return lines.join(' \\\n')
}
