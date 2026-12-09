import { Marked } from "marked";
import DOMPurify from "dompurify";

export interface MarkdownRenderOptions {
  gfm?: boolean;
  breaks?: boolean;
  fullDocument?: boolean;
}

export const SAMPLE_MARKDOWN = `# DevBox Markdown 预览示例

支持 **GitHub Flavored Markdown (GFM)** 实时解析与安全预览，可用于文档编写、README 校对和 HTML 导出。

## 常用语法

- **粗体**、*斜体*、~~删除线~~ 与 \`行内代码\`
- [链接示例](https://example.com)

### 任务列表

- [x] 支持 GFM 表格与任务列表
- [x] 支持 HTML 源码查看与一键复制
- [ ] 支持导出独立 HTML 文档

### 表格

| 功能 | 说明 | 状态 |
| :--- | :--- | :---: |
| 实时预览 | 输入即刻渲染 | 已支持 |
| XSS 过滤 | DOMPurify 安全清洗 | 已启用 |
| 导出文件 | 片段或完整 HTML | 已支持 |

### 代码块

\`\`\`typescript
function greet(name: string): string {
  return \`Hello, \${name}!\`;
}
\`\`\`

> 提示：可在工具栏切换「HTML 片段」与「完整 HTML 文档」，并一键导出为 \`.html\` 文件。
`;

function wrapFullHtmlDocument(bodyHtml: string): string {
  return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Markdown Export</title>
  <style>
    body {
      max-width: 820px;
      margin: 2rem auto;
      padding: 0 1.25rem;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
      line-height: 1.7;
      color: #1f2328;
      background-color: #ffffff;
    }
    h1, h2, h3, h4 { margin-top: 1.5em; margin-bottom: 0.5em; font-weight: 600; }
    h1 { font-size: 1.85rem; border-bottom: 1px solid #d0d7de; padding-bottom: 0.3em; }
    h2 { font-size: 1.4rem; border-bottom: 1px solid #d0d7de; padding-bottom: 0.25em; }
    pre { background: #f6f8fa; padding: 0.9rem 1rem; border-radius: 6px; overflow-x: auto; }
    code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 0.9em; background: #f6f8fa; padding: 0.15em 0.35em; border-radius: 4px; }
    pre code { background: transparent; padding: 0; }
    blockquote { margin: 1em 0; padding: 0.25em 1em; color: #57606a; border-left: 4px solid #d0d7de; }
    table { border-collapse: collapse; width: 100%; margin: 1em 0; }
    th, td { border: 1px solid #d0d7de; padding: 0.45em 0.75em; text-align: left; }
    th { background: #f6f8fa; font-weight: 600; }
    hr { border: none; border-top: 1px solid #d0d7de; margin: 1.5em 0; }
    img { max-width: 100%; }
  </style>
</head>
<body>
${bodyHtml}
</body>
</html>`;
}

export function renderMarkdownToHtml(
  markdown: string,
  options: MarkdownRenderOptions = {}
): string {
  if (!markdown.trim()) {
    return "";
  }

  const { gfm = true, breaks = true, fullDocument = false } = options;
  const parser = new Marked({
    gfm,
    breaks,
  });

  const rawHtml = parser.parse(markdown) as string;
  const cleanHtml = DOMPurify.sanitize(rawHtml, {
    USE_PROFILES: { html: true },
  }).trim();

  return fullDocument ? wrapFullHtmlDocument(cleanHtml) : cleanHtml;
}
