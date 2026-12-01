export namespace main {
	
	export class ApiRoute {
	    id: string;
	    method: string;
	    path: string;
	    handler: string;
	    response: string;
	    desc: string;
	
	    static createFrom(source: any = {}) {
	        return new ApiRoute(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.method = source["method"];
	        this.path = source["path"];
	        this.handler = source["handler"];
	        this.response = source["response"];
	        this.desc = source["desc"];
	    }
	}
	export class ServiceLog {
	    time: string;
	    level: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ServiceLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.level = source["level"];
	        this.message = source["message"];
	    }
	}
	export class ApiService {
	    id: string;
	    name: string;
	    description: string;
	    port: number;
	    routes: ApiRoute[];
	    imports: string[];
	    middleware: string[];
	    globalCode: string;
	    status: string;
	    pid: number;
	    createdAt: string;
	    updatedAt: string;
	    logs: ServiceLog[];
	
	    static createFrom(source: any = {}) {
	        return new ApiService(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.port = source["port"];
	        this.routes = this.convertValues(source["routes"], ApiRoute);
	        this.imports = source["imports"];
	        this.middleware = source["middleware"];
	        this.globalCode = source["globalCode"];
	        this.status = source["status"];
	        this.pid = source["pid"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.logs = this.convertValues(source["logs"], ServiceLog);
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
	export class ExecResult {
	    affected: number;
	    message: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ExecResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.affected = source["affected"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}
	export class Exercise {
	    id: string;
	    title: string;
	    category: string;
	    difficulty: string;
	    order: number;
	    description: string;
	    hint: string;
	    solution: string;
	    validateType: string;
	    expectedSQL: string;
	    minRows: number;
	
	    static createFrom(source: any = {}) {
	        return new Exercise(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.difficulty = source["difficulty"];
	        this.order = source["order"];
	        this.description = source["description"];
	        this.hint = source["hint"];
	        this.solution = source["solution"];
	        this.validateType = source["validateType"];
	        this.expectedSQL = source["expectedSQL"];
	        this.minRows = source["minRows"];
	    }
	}
	export class QueryResult {
	    columns: string[];
	    rows: any[][];
	    affected: number;
	    message: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new QueryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = source["columns"];
	        this.rows = source["rows"];
	        this.affected = source["affected"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}
	export class ExerciseResult {
	    success: boolean;
	    message: string;
	    error: string;
	    yourResult?: QueryResult;
	    expectedResult?: QueryResult;
	
	    static createFrom(source: any = {}) {
	        return new ExerciseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.error = source["error"];
	        this.yourResult = this.convertValues(source["yourResult"], QueryResult);
	        this.expectedResult = this.convertValues(source["expectedResult"], QueryResult);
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
	export class ImportResult {
	    success: boolean;
	    count: number;
	    message: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.count = source["count"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}
	export class Lesson {
	    id: string;
	    title: string;
	    category: string;
	    difficulty: string;
	    order: number;
	    description: string;
	    content: string;
	    example: string;
	
	    static createFrom(source: any = {}) {
	        return new Lesson(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.difficulty = source["difficulty"];
	        this.order = source["order"];
	        this.description = source["description"];
	        this.content = source["content"];
	        this.example = source["example"];
	    }
	}
	
	
	export class ServiceResult {
	    success: boolean;
	    message: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ServiceResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}

}

