export namespace converter {
	
	export class NumberBaseResult {
	    binary: string;
	    octal: string;
	    decimal: string;
	    hex: string;
	
	    static createFrom(source: any = {}) {
	        return new NumberBaseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.binary = source["binary"];
	        this.octal = source["octal"];
	        this.decimal = source["decimal"];
	        this.hex = source["hex"];
	    }
	}

}

export namespace encoding {
	
	export class JWTResult {
	    header: string;
	    payload: string;
	    signature: string;
	    claims: Record<string, string>;
	    expired: boolean;
	    hasExp: boolean;
	
	    static createFrom(source: any = {}) {
	        return new JWTResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.header = source["header"];
	        this.payload = source["payload"];
	        this.signature = source["signature"];
	        this.claims = source["claims"];
	        this.expired = source["expired"];
	        this.hasExp = source["hasExp"];
	    }
	}
	export class QueryParam {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new QueryParam(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}

}

export namespace file {
	
	export class HashResult {
	    md5: string;
	    sha1: string;
	    sha256: string;
	    sha512: string;
	
	    static createFrom(source: any = {}) {
	        return new HashResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.md5 = source["md5"];
	        this.sha1 = source["sha1"];
	        this.sha256 = source["sha256"];
	        this.sha512 = source["sha512"];
	    }
	}
	export class PickedFile {
	    name: string;
	    path: string;
	    size: number;
	    mimeType: string;
	    dataBase64: string;
	
	    static createFrom(source: any = {}) {
	        return new PickedFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.mimeType = source["mimeType"];
	        this.dataBase64 = source["dataBase64"];
	    }
	}
	export class TreeNode {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size?: number;
	    children?: TreeNode[];
	
	    static createFrom(source: any = {}) {
	        return new TreeNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.children = this.convertValues(source["children"], TreeNode);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TreeOptions {
	    rootPath: string;
	    maxDepth: number;
	    includeFiles: boolean;
	    includeDirs: boolean;
	    showHidden: boolean;
	    showSize: boolean;
	    excludeDirs: string[];
	    excludeFiles: string[];
	
	    static createFrom(source: any = {}) {
	        return new TreeOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rootPath = source["rootPath"];
	        this.maxDepth = source["maxDepth"];
	        this.includeFiles = source["includeFiles"];
	        this.includeDirs = source["includeDirs"];
	        this.showHidden = source["showHidden"];
	        this.showSize = source["showSize"];
	        this.excludeDirs = source["excludeDirs"];
	        this.excludeFiles = source["excludeFiles"];
	    }
	}
	export class TreeResult {
	    root?: TreeNode;
	    dirCount: number;
	    fileCount: number;
	
	    static createFrom(source: any = {}) {
	        return new TreeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = this.convertValues(source["root"], TreeNode);
	        this.dirCount = source["dirCount"];
	        this.fileCount = source["fileCount"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace network {
	
	export class DNSResult {
	    domain: string;
	    a: string[];
	    aaaa: string[];
	    cname: string;
	    mx: string[];
	    txt: string[];
	    ns: string[];
	
	    static createFrom(source: any = {}) {
	        return new DNSResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domain = source["domain"];
	        this.a = source["a"];
	        this.aaaa = source["aaaa"];
	        this.cname = source["cname"];
	        this.mx = source["mx"];
	        this.txt = source["txt"];
	        this.ns = source["ns"];
	    }
	}
	export class HTTPRequest {
	    method: string;
	    url: string;
	    headers: Record<string, string>;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new HTTPRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.method = source["method"];
	        this.url = source["url"];
	        this.headers = source["headers"];
	        this.body = source["body"];
	    }
	}
	export class HTTPResponse {
	    statusCode: number;
	    status: string;
	    headers: Record<string, string>;
	    body: string;
	    durationMs: number;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new HTTPResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statusCode = source["statusCode"];
	        this.status = source["status"];
	        this.headers = source["headers"];
	        this.body = source["body"];
	        this.durationMs = source["durationMs"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}
	export class PingResult {
	    host: string;
	    success: boolean;
	    output: string;
	    latencyMs: number;
	
	    static createFrom(source: any = {}) {
	        return new PingResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.success = source["success"];
	        this.output = source["output"];
	        this.latencyMs = source["latencyMs"];
	    }
	}
	export class TCPTestResult {
	    connected: boolean;
	    latencyMs: number;
	    response: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new TCPTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.latencyMs = source["latencyMs"];
	        this.response = source["response"];
	        this.error = source["error"];
	    }
	}
	export class WSConnectOptions {
	    url: string;
	    headers: Record<string, string>;
	    origin: string;
	    subprotocols: string[];
	    basicAuth: string;
	    insecureSkipVerify: boolean;
	    showPingPong: boolean;
	    enableSlash: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WSConnectOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.headers = source["headers"];
	        this.origin = source["origin"];
	        this.subprotocols = source["subprotocols"];
	        this.basicAuth = source["basicAuth"];
	        this.insecureSkipVerify = source["insecureSkipVerify"];
	        this.showPingPong = source["showPingPong"];
	        this.enableSlash = source["enableSlash"];
	    }
	}

}

export namespace storage {
	
	export class ToolHistory {
	    id: number;
	    toolId: string;
	    content: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new ToolHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.toolId = source["toolId"];
	        this.content = source["content"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace system {
	
	export class DiskInfo {
	    mountpoint: string;
	    fstype: string;
	    totalGb: number;
	    usedGb: number;
	    usagePct: number;
	
	    static createFrom(source: any = {}) {
	        return new DiskInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mountpoint = source["mountpoint"];
	        this.fstype = source["fstype"];
	        this.totalGb = source["totalGb"];
	        this.usedGb = source["usedGb"];
	        this.usagePct = source["usagePct"];
	    }
	}
	export class NetIfaceInfo {
	    name: string;
	    mac: string;
	    addresses: string[];
	
	    static createFrom(source: any = {}) {
	        return new NetIfaceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mac = source["mac"];
	        this.addresses = source["addresses"];
	    }
	}
	export class PortEntry {
	    port: number;
	    protocol: string;
	    pid: number;
	    processName: string;
	    processPath: string;
	    address: string;
	    remoteAddr: string;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new PortEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.protocol = source["protocol"];
	        this.pid = source["pid"];
	        this.processName = source["processName"];
	        this.processPath = source["processPath"];
	        this.address = source["address"];
	        this.remoteAddr = source["remoteAddr"];
	        this.state = source["state"];
	    }
	}
	export class ProcessEntry {
	    pid: number;
	    ppid: number;
	    name: string;
	    path: string;
	    threads: number;
	    memoryMb: number;
	
	    static createFrom(source: any = {}) {
	        return new ProcessEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.ppid = source["ppid"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.threads = source["threads"];
	        this.memoryMb = source["memoryMb"];
	    }
	}
	export class SystemInfo {
	    hostname: string;
	    os: string;
	    platform: string;
	    kernelArch: string;
	    uptimeSec: number;
	    cpuModel: string;
	    cpuCores: number;
	    cpuThreads: number;
	    cpuUsagePct: number;
	    memTotalGb: number;
	    memUsedGb: number;
	    memUsagePct: number;
	    disks: DiskInfo[];
	    netIfaces: NetIfaceInfo[];
	
	    static createFrom(source: any = {}) {
	        return new SystemInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostname = source["hostname"];
	        this.os = source["os"];
	        this.platform = source["platform"];
	        this.kernelArch = source["kernelArch"];
	        this.uptimeSec = source["uptimeSec"];
	        this.cpuModel = source["cpuModel"];
	        this.cpuCores = source["cpuCores"];
	        this.cpuThreads = source["cpuThreads"];
	        this.cpuUsagePct = source["cpuUsagePct"];
	        this.memTotalGb = source["memTotalGb"];
	        this.memUsedGb = source["memUsedGb"];
	        this.memUsagePct = source["memUsagePct"];
	        this.disks = this.convertValues(source["disks"], DiskInfo);
	        this.netIfaces = this.convertValues(source["netIfaces"], NetIfaceInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace timeutil {
	
	export class TimestampResult {
	    unixSec: number;
	    unixMilli: number;
	    localTime: string;
	    targetTime: string;
	    iso8601: string;
	    utc: string;
	
	    static createFrom(source: any = {}) {
	        return new TimestampResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.unixSec = source["unixSec"];
	        this.unixMilli = source["unixMilli"];
	        this.localTime = source["localTime"];
	        this.targetTime = source["targetTime"];
	        this.iso8601 = source["iso8601"];
	        this.utc = source["utc"];
	    }
	}

}

