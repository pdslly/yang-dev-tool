import type { Component } from "vue";

export interface ToolCategory {
  id: string;
  name: string;
  icon: string;
}

export interface ToolDefinition {
  id: string;
  name: string;
  description: string;
  category: string;
  icon: string;
  route: string;
  keywords: string[];
  featured?: boolean;
  component: () => Promise<{ default: Component }>;
}

export const toolCategories: ToolCategory[] = [
  { id: "system", name: "系统工具", icon: "MonitorCog" },
  { id: "converters", name: "数据转换", icon: "ArrowLeftRight" },
  { id: "encoding", name: "编码解码", icon: "Binary" },
  { id: "formatters", name: "格式化", icon: "AlignLeft" },
  { id: "generators", name: "生成器", icon: "Sparkles" },
  { id: "text", name: "文本工具", icon: "Type" },
  { id: "media", name: "媒体工具", icon: "Image" },
  { id: "network", name: "网络工具", icon: "Globe" },
  { id: "time", name: "时间工具", icon: "Clock" },
  { id: "files", name: "文件工具", icon: "Folder" },
];

export const toolRegistry: ToolDefinition[] = [
  // 系统工具
  {
    id: "port-manager",
    name: "Port Manager",
    description: "查看本机端口占用、进程详情，支持搜索与一键释放端口",
    category: "system",
    icon: "Network",
    route: "/tools/port-manager",
    keywords: ["port", "端口", "占用", "tcp", "udp", "pid", "kill", "释放"],
    featured: true,
    component: () => import("@/views/tools/PortManagerView.vue"),
  },
  {
    id: "process-manager",
    name: "Process Manager",
    description: "查看运行中的系统进程信息，支持搜索与安全结束进程",
    category: "system",
    icon: "Cpu",
    route: "/tools/process-manager",
    keywords: ["process", "进程", "任务管理器", "pid", "内存", "kill"],
    component: () => import("@/views/tools/ProcessManagerView.vue"),
  },
  {
    id: "system-info",
    name: "System Information",
    description: "查看操作系统、CPU、内存、磁盘及网络接口实时信息",
    category: "system",
    icon: "Info",
    route: "/tools/system-info",
    keywords: ["system", "sysinfo", "系统信息", "cpu", "内存", "磁盘", "ip"],
    component: () => import("@/views/tools/SystemInfoView.vue"),
  },

  // 数据转换
  {
    id: "json-yaml",
    name: "JSON <> YAML",
    description: "JSON 与 YAML 数据格式双向转换与语法校验",
    category: "converters",
    icon: "FileCode2",
    route: "/tools/json-yaml",
    keywords: ["json", "yaml", "yml", "转换", "convert"],
    component: () => import("@/views/tools/JsonYamlView.vue"),
  },
  {
    id: "number-base",
    name: "Number Base Converter",
    description: "二进制、八进制、十进制、十六进制数值实时互转",
    category: "converters",
    icon: "Hash",
    route: "/tools/number-base",
    keywords: [
      "number",
      "base",
      "进制",
      "hex",
      "binary",
      "octal",
      "十进制",
      "十六进制",
    ],
    component: () => import("@/views/tools/NumberBaseView.vue"),
  },
  {
    id: "markdown-html",
    name: "Markdown to HTML",
    description: "Markdown 实时转换为 HTML，支持富文本预览、源码查看与导出",
    category: "converters",
    icon: "FileCode",
    route: "/tools/markdown-html",
    keywords: ["markdown", "md", "html", "preview", "预览", "转换", "gfm"],
    component: () => import("@/views/tools/MarkdownHtmlView.vue"),
  },

  // 编码解码
  {
    id: "html-encoder",
    name: "HTML Encoder / Decoder",
    description: "HTML 实体字符与特殊符号双向编码与解码",
    category: "encoding",
    icon: "Code2",
    route: "/tools/html-encoder",
    keywords: ["html", "entity", "编码", "解码", "转义"],
    component: () => import("@/views/tools/HtmlEncoderView.vue"),
  },
  {
    id: "url-encoder",
    name: "URL Encoder / Decoder",
    description: "URL 编码解码与 Query String 查询参数解析",
    category: "encoding",
    icon: "Link",
    route: "/tools/url-encoder",
    keywords: ["url", "uri", "encode", "decode", "query", "参数", "编码"],
    featured: true,
    component: () => import("@/views/tools/UrlEncoderView.vue"),
  },
  {
    id: "base64",
    name: "Base64 Encoder / Decoder",
    description: "Base64 文本双向编码与解码，支持自动识别输入格式",
    category: "encoding",
    icon: "FileDigit",
    route: "/tools/base64",
    keywords: ["base64", "encode", "decode", "编码", "解码"],
    featured: true,
    component: () => import("@/views/tools/Base64View.vue"),
  },
  {
    id: "jwt-decoder",
    name: "JWT Decoder",
    description: "解析 JWT Token 的 Header、Payload、Signature 与过期时间",
    category: "encoding",
    icon: "KeyRound",
    route: "/tools/jwt-decoder",
    keywords: ["jwt", "token", "json web token", "解析", "解码", "鉴权"],
    featured: true,
    component: () => import("@/views/tools/JwtDecoderView.vue"),
  },
  {
    id: "unicode",
    name: "Unicode Converter",
    description: "Unicode (\\uXXXX) 转义序列与可读文本双向转换",
    category: "encoding",
    icon: "Languages",
    route: "/tools/unicode",
    keywords: ["unicode", "utf8", "ascii", "转义", "中文"],
    component: () => import("@/views/tools/UnicodeView.vue"),
  },

  // 格式化
  {
    id: "json-formatter",
    name: "JSON Formatter",
    description: "JSON 格式化缩进、压缩、语法校验与高亮显示",
    category: "formatters",
    icon: "Braces",
    route: "/tools/json-formatter",
    keywords: [
      "json",
      "format",
      "minify",
      "validate",
      "格式化",
      "压缩",
      "校验",
    ],
    featured: true,
    component: () => import("@/views/tools/JsonFormatterView.vue"),
  },
  {
    id: "xml-formatter",
    name: "XML Formatter",
    description: "XML 文档格式化缩进、压缩与标签结构校验",
    category: "formatters",
    icon: "FileCode",
    route: "/tools/xml-formatter",
    keywords: ["xml", "format", "格式化", "压缩"],
    component: () => import("@/views/tools/XmlFormatterView.vue"),
  },
  {
    id: "sql-formatter",
    name: "SQL Formatter",
    description: "SQL 查询语句美化格式化，支持多种数据库方言",
    category: "formatters",
    icon: "Database",
    route: "/tools/sql-formatter",
    keywords: ["sql", "mysql", "postgres", "sqlite", "格式化", "美化"],
    component: () => import("@/views/tools/SqlFormatterView.vue"),
  },
  {
    id: "yaml-formatter",
    name: "YAML Formatter",
    description: "YAML 配置文件缩进规范化与语法错误检查",
    category: "formatters",
    icon: "FileText",
    route: "/tools/yaml-formatter",
    keywords: ["yaml", "yml", "format", "格式化"],
    component: () => import("@/views/tools/YamlFormatterView.vue"),
  },

  // 生成器
  {
    id: "uuid",
    name: "UUID Generator",
    description: "批量生成标准 UUID v4，支持大小写与连字符选项",
    category: "generators",
    icon: "Fingerprint",
    route: "/tools/uuid",
    keywords: ["uuid", "guid", "id", "生成", "随机"],
    featured: true,
    component: () => import("@/views/tools/UuidGeneratorView.vue"),
  },
  {
    id: "random-string",
    name: "Random String",
    description: "按指定长度和字符集批量生成随机字符串或密钥",
    category: "generators",
    icon: "Shuffle",
    route: "/tools/random-string",
    keywords: ["random", "string", "随机字符串", "密钥", "token"],
    component: () => import("@/views/tools/RandomStringView.vue"),
  },
  {
    id: "password",
    name: "Password Generator",
    description: "高强度随机密码生成与密码安全强度实时评估",
    category: "generators",
    icon: "ShieldCheck",
    route: "/tools/password",
    keywords: ["password", "密码", "生成", "安全"],
    component: () => import("@/views/tools/PasswordGeneratorView.vue"),
  },
  {
    id: "lorem-ipsum",
    name: "Lorem Ipsum",
    description: "快速生成排版测试用的英文或中文占位段落文本",
    category: "generators",
    icon: "Pilcrow",
    route: "/tools/lorem-ipsum",
    keywords: ["lorem", "ipsum", "占位文本", "假文", "测试文本"],
    component: () => import("@/views/tools/LoremIpsumView.vue"),
  },
  {
    id: "mock-json",
    name: "Mock JSON",
    description: "根据字段规则批量生成结构化 Mock JSON 测试数据",
    category: "generators",
    icon: "FileJson",
    route: "/tools/mock-json",
    keywords: ["mock", "json", "假数据", "测试数据", "生成"],
    component: () => import("@/views/tools/MockJsonView.vue"),
  },
  {
    id: "qr-code",
    name: "QR Code Generator",
    description: "自定义颜色、尺寸、容错率与中心 LOGO 的二维码实时生成与导出",
    category: "generators",
    icon: "QrCode",
    route: "/tools/qr-code",
    keywords: ["qr", "qrcode", "二维码", "logo", "生成", "条码"],
    featured: true,
    component: () => import("@/views/tools/QrCodeGeneratorView.vue"),
  },

  // 文本工具
  {
    id: "text-diff",
    name: "Text Diff",
    description: "双栏文本逐行对比与增删改差异高亮显示",
    category: "text",
    icon: "GitCompare",
    route: "/tools/text-diff",
    keywords: ["diff", "compare", "对比", "差异", "文本"],
    component: () => import("@/views/tools/TextDiffView.vue"),
  },
  {
    id: "regex-tester",
    name: "Regex Tester",
    description: "正则表达式实时匹配高亮、捕获组提取与常用规则预设",
    category: "text",
    icon: "Regex",
    route: "/tools/regex-tester",
    keywords: ["regex", "regexp", "正则", "匹配", "表达式"],
    component: () => import("@/views/tools/RegexTesterView.vue"),
  },
  {
    id: "case-converter",
    name: "Case Converter",
    description: "camelCase、snake_case、kebab-case、PascalCase 等命名转换",
    category: "text",
    icon: "CaseSensitive",
    route: "/tools/case-converter",
    keywords: ["case", "camel", "snake", "kebab", "大小写", "命名转换"],
    component: () => import("@/views/tools/CaseConverterView.vue"),
  },
  {
    id: "char-counter",
    name: "Character Counter",
    description: "实时统计字符数、词数、行数、UTF-8 字节数及高频词",
    category: "text",
    icon: "WholeWord",
    route: "/tools/char-counter",
    keywords: ["character", "word", "count", "字数统计", "字符数"],
    component: () => import("@/views/tools/CharCounterView.vue"),
  },

  // 媒体工具
  {
    id: "image-converter",
    name: "Image Converter",
    description: "本地图片格式转换，支持 PNG、JPEG、WebP、BMP、GIF",
    category: "media",
    icon: "ImagePlus",
    route: "/tools/image-converter",
    keywords: ["image", "png", "jpg", "webp", "图片转换", "格式"],
    component: () => import("@/views/tools/ImageConverterView.vue"),
  },
  {
    id: "ico-converter",
    name: "ICO Converter",
    description: "将图片转换为多分辨率 Windows/Web .ico 图标，预设常用尺寸",
    category: "media",
    icon: "AppWindow",
    route: "/tools/ico-converter",
    keywords: ["ico", "icon", "favicon", "图标", "尺寸", "图片转ico"],
    component: () => import("@/views/tools/IcoConverterView.vue"),
  },
  {
    id: "image-compressor",
    name: "Image Compressor",
    description: "本地图片无损/有损质量压缩与尺寸缩放，保护隐私",
    category: "media",
    icon: "Minimize2",
    route: "/tools/image-compressor",
    keywords: ["image", "compress", "图片压缩", "体积优化"],
    component: () => import("@/views/tools/ImageCompressorView.vue"),
  },
  {
    id: "pdf-tools",
    name: "PDF Tools",
    description: "本地 PDF 文档信息查看、多文件合并与页面拆分",
    category: "media",
    icon: "FileSpreadsheet",
    route: "/tools/pdf-tools",
    keywords: ["pdf", "merge", "split", "合并", "拆分"],
    component: () => import("@/views/tools/PdfToolsView.vue"),
  },

  // 网络工具
  {
    id: "ping",
    name: "Ping Tester",
    description: "测试目标主机或 IP 的网络连通性与往返延迟统计",
    category: "network",
    icon: "Activity",
    route: "/tools/ping",
    keywords: ["ping", "latency", "延迟", "连通性", "网络"],
    component: () => import("@/views/tools/PingTesterView.vue"),
  },
  {
    id: "dns-lookup",
    name: "DNS Lookup",
    description: "查询域名 A、AAAA、CNAME、MX、TXT、NS 等 DNS 解析记录",
    category: "network",
    icon: "SearchCheck",
    route: "/tools/dns-lookup",
    keywords: ["dns", "domain", "域名解析", "mx", "txt", "cname"],
    component: () => import("@/views/tools/DnsLookupView.vue"),
  },
  {
    id: "tcp-tester",
    name: "TCP Tester",
    description: "测试 TCP 端口连通性并支持发送/接收自定义文本报文",
    category: "network",
    icon: "PlugZap",
    route: "/tools/tcp-tester",
    keywords: ["tcp", "socket", "端口测试", "连通性"],
    component: () => import("@/views/tools/TcpTesterView.vue"),
  },
  {
    id: "http-client",
    name: "HTTP Client",
    description: "轻量级本地 HTTP/REST API 请求调试工具，支持历史记录",
    category: "network",
    icon: "Send",
    route: "/tools/http-client",
    keywords: ["http", "api", "rest", "get", "post", "请求", "接口调试"],
    component: () => import("@/views/tools/HttpClientView.vue"),
  },
  {
    id: "websocket-tester",
    name: "WebSocket Tester",
    description: "基于 wscat 风格的 WebSocket 客户端连接与服务端监听调试工具",
    category: "network",
    icon: "Radio",
    route: "/tools/websocket-tester",
    keywords: ["websocket", "ws", "wss", "wscat", "socket", "长连接", "服务端监听"],
    component: () => import("@/views/tools/WebSocketTesterView.vue"),
  },

  // 时间工具
  {
    id: "timestamp",
    name: "Timestamp Converter",
    description: "秒级与毫秒级 Unix 时间戳与本地/指定时区时间互转",
    category: "time",
    icon: "Timer",
    route: "/tools/timestamp",
    keywords: ["timestamp", "unix", "epoch", "时间戳", "日期"],
    featured: true,
    component: () => import("@/views/tools/TimestampView.vue"),
  },
  {
    id: "timezone",
    name: "Timezone Converter",
    description: "全球主要时区时间实时对照与跨时区时间转换",
    category: "time",
    icon: "Globe2",
    route: "/tools/timezone",
    keywords: ["timezone", "utc", "gmt", "时区", "转换"],
    component: () => import("@/views/tools/TimezoneView.vue"),
  },
  {
    id: "cron-parser",
    name: "Cron Parser",
    description: "解析 Cron 定时表达式含义并预测未来多次执行时间",
    category: "time",
    icon: "CalendarClock",
    route: "/tools/cron-parser",
    keywords: ["cron", "crontab", "定时任务", "表达式"],
    component: () => import("@/views/tools/CronParserView.vue"),
  },

  // 文件工具
  {
    id: "hash-generator",
    name: "Hash Generator",
    description: "计算文本或本地文件的 MD5、SHA1、SHA256、SHA512 摘要",
    category: "files",
    icon: "Shield",
    route: "/tools/hash-generator",
    keywords: ["hash", "md5", "sha1", "sha256", "sha512", "哈希", "校验"],
    component: () => import("@/views/tools/HashGeneratorView.vue"),
  },
  {
    id: "file-size",
    name: "File Size Converter",
    description: "Bit、Byte、KB/KiB、MB/MiB、GB/GiB、TB 等存储单位换算",
    category: "files",
    icon: "HardDrive",
    route: "/tools/file-size",
    keywords: ["size", "byte", "kb", "mb", "gb", "文件大小", "单位换算"],
    component: () => import("@/views/tools/FileSizeView.vue"),
  },
  {
    id: "file-compare",
    name: "File Compare",
    description: "本地双文件哈希一致性校验与文本内容差异对比",
    category: "files",
    icon: "Files",
    route: "/tools/file-compare",
    keywords: ["file", "compare", "diff", "文件对比", "校验"],
    component: () => import("@/views/tools/FileCompareView.vue"),
  },
  {
    id: "directory-tree",
    name: "Directory Tree Generator",
    description: "Generate a tree view of your directory structure.",
    category: "files",
    icon: "FolderTree",
    route: "/tools/directory-tree",
    keywords: ["tree", "directory", "folder", "目录树", "文件夹", "结构", "markdown", "json"],
    component: () => import("@/views/tools/DirectoryTreeView.vue"),
  },
];

export function getToolById(id: string): ToolDefinition | undefined {
  return toolRegistry.find((t) => t.id === id);
}

export function getCategoryById(id: string): ToolCategory | undefined {
  return toolCategories.find((c) => c.id === id);
}

export function getToolsByCategory(categoryId: string): ToolDefinition[] {
  return toolRegistry.filter((t) => t.category === categoryId);
}

export function searchTools(query: string): ToolDefinition[] {
  const q = query.trim().toLowerCase();
  if (!q) return toolRegistry;
  return toolRegistry.filter((tool) => {
    const cat = getCategoryById(tool.category)?.name.toLowerCase() ?? "";
    return (
      tool.name.toLowerCase().includes(q) ||
      tool.description.toLowerCase().includes(q) ||
      tool.category.toLowerCase().includes(q) ||
      cat.includes(q) ||
      tool.keywords.some((k) => k.toLowerCase().includes(q))
    );
  });
}
