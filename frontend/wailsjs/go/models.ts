export namespace config {
	
	export class AppSettings {
	    keepaliveInterval: number;
	    minimizeToTray: boolean;
	    startMinimized: boolean;
	    startOnBoot: boolean;
	    closeAction: string;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keepaliveInterval = source["keepaliveInterval"];
	        this.minimizeToTray = source["minimizeToTray"];
	        this.startMinimized = source["startMinimized"];
	        this.startOnBoot = source["startOnBoot"];
	        this.closeAction = source["closeAction"];
	    }
	}
	export class PortPreset {
	    name: string;
	    port: number;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new PortPreset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.port = source["port"];
	        this.description = source["description"];
	    }
	}
	export class TunnelProfile {
	    id: string;
	    name: string;
	    sshHost: string;
	    sshPort: number;
	    sshUser: string;
	    authType: string;
	    keyFile?: string;
	    jumpHost?: string;
	    jumpPort?: number;
	    jumpUser?: string;
	    forwardType: string;
	    localHost: string;
	    localPort: number;
	    remoteHost: string;
	    remotePort: number;
	    autoStart: boolean;
	    autoReconnect: boolean;
	    lazyConnect: boolean;
	    idleTimeout: number;
	    keepaliveInterval?: number;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new TunnelProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sshHost = source["sshHost"];
	        this.sshPort = source["sshPort"];
	        this.sshUser = source["sshUser"];
	        this.authType = source["authType"];
	        this.keyFile = source["keyFile"];
	        this.jumpHost = source["jumpHost"];
	        this.jumpPort = source["jumpPort"];
	        this.jumpUser = source["jumpUser"];
	        this.forwardType = source["forwardType"];
	        this.localHost = source["localHost"];
	        this.localPort = source["localPort"];
	        this.remoteHost = source["remoteHost"];
	        this.remotePort = source["remotePort"];
	        this.autoStart = source["autoStart"];
	        this.autoReconnect = source["autoReconnect"];
	        this.lazyConnect = source["lazyConnect"];
	        this.idleTimeout = source["idleTimeout"];
	        this.keepaliveInterval = source["keepaliveInterval"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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

export namespace main {
	
	export class ExportResult {
	    text: string;
	    count: number;
	    path?: string;
	    backup?: string;
	    aliases: string[];
	    commands: sshcli.CommandExport[];
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.count = source["count"];
	        this.path = source["path"];
	        this.backup = source["backup"];
	        this.aliases = source["aliases"];
	        this.commands = this.convertValues(source["commands"], sshcli.CommandExport);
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
	export class TunnelProfileInput {
	    id?: string;
	    name: string;
	    sshHost: string;
	    sshPort: number;
	    sshUser: string;
	    authType: string;
	    keyFile?: string;
	    password?: string;
	    passphrase?: string;
	    jumpHost?: string;
	    jumpPort?: number;
	    jumpUser?: string;
	    forwardType: string;
	    localHost: string;
	    localPort: number;
	    remoteHost: string;
	    remotePort: number;
	    autoStart: boolean;
	    autoReconnect: boolean;
	    lazyConnect: boolean;
	    idleTimeout: number;
	    keepaliveInterval: number;
	
	    static createFrom(source: any = {}) {
	        return new TunnelProfileInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sshHost = source["sshHost"];
	        this.sshPort = source["sshPort"];
	        this.sshUser = source["sshUser"];
	        this.authType = source["authType"];
	        this.keyFile = source["keyFile"];
	        this.password = source["password"];
	        this.passphrase = source["passphrase"];
	        this.jumpHost = source["jumpHost"];
	        this.jumpPort = source["jumpPort"];
	        this.jumpUser = source["jumpUser"];
	        this.forwardType = source["forwardType"];
	        this.localHost = source["localHost"];
	        this.localPort = source["localPort"];
	        this.remoteHost = source["remoteHost"];
	        this.remotePort = source["remotePort"];
	        this.autoStart = source["autoStart"];
	        this.autoReconnect = source["autoReconnect"];
	        this.lazyConnect = source["lazyConnect"];
	        this.idleTimeout = source["idleTimeout"];
	        this.keepaliveInterval = source["keepaliveInterval"];
	    }
	}

}

export namespace sshcli {
	
	export class Candidate {
	    key: string;
	    source: string;
	    profile: config.TunnelProfile;
	    warnings: string[];
	    duplicate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Candidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.source = source["source"];
	        this.profile = this.convertValues(source["profile"], config.TunnelProfile);
	        this.warnings = source["warnings"];
	        this.duplicate = source["duplicate"];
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
	export class CommandExport {
	    names: string[];
	    command: string;
	    notes: string[];
	
	    static createFrom(source: any = {}) {
	        return new CommandExport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.names = source["names"];
	        this.command = source["command"];
	        this.notes = source["notes"];
	    }
	}
	export class Preview {
	    source: string;
	    candidates: Candidate[];
	    errors: string[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Preview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.candidates = this.convertValues(source["candidates"], Candidate);
	        this.errors = source["errors"];
	        this.warnings = source["warnings"];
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

export namespace stats {
	
	export class TunnelStats {
	    id: string;
	    status: string;
	    bytesIn: number;
	    bytesOut: number;
	    activeConnections: number;
	    totalConnections: number;
	    // Go type: time
	    startedAt?: any;
	    lastError?: string;
	    // Go type: time
	    lastErrorAt?: any;
	    latencyMs: number;
	    reconnectCount: number;
	    uptimeSeconds: number;
	
	    static createFrom(source: any = {}) {
	        return new TunnelStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.status = source["status"];
	        this.bytesIn = source["bytesIn"];
	        this.bytesOut = source["bytesOut"];
	        this.activeConnections = source["activeConnections"];
	        this.totalConnections = source["totalConnections"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.lastError = source["lastError"];
	        this.lastErrorAt = this.convertValues(source["lastErrorAt"], null);
	        this.latencyMs = source["latencyMs"];
	        this.reconnectCount = source["reconnectCount"];
	        this.uptimeSeconds = source["uptimeSeconds"];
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

