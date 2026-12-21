export namespace models {
	
	export class BoardTask {
	    id: number;
	    title: string;
	    description: string;
	    column_id?: number;
	    category_id: number;
	    start_date: string;
	    end_date: string;
	    total_seconds: number;
	    position: number;
	    in_backlog: boolean;
	    archived: boolean;
	    created_at: string;
	    updated_at: string;
	    category_name: string;
	    category_color: string;
	    daily_avg: number;
	
	    static createFrom(source: any = {}) {
	        return new BoardTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.column_id = source["column_id"];
	        this.category_id = source["category_id"];
	        this.start_date = source["start_date"];
	        this.end_date = source["end_date"];
	        this.total_seconds = source["total_seconds"];
	        this.position = source["position"];
	        this.in_backlog = source["in_backlog"];
	        this.archived = source["archived"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	        this.category_name = source["category_name"];
	        this.category_color = source["category_color"];
	        this.daily_avg = source["daily_avg"];
	    }
	}
	export class Category {
	    id: number;
	    name: string;
	    color: string;
	    icon: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.color = source["color"];
	        this.icon = source["icon"];
	        this.created_at = source["created_at"];
	    }
	}
	export class CategoryDist {
	    name: string;
	    color: string;
	    hours: number;
	
	    static createFrom(source: any = {}) {
	        return new CategoryDist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.color = source["color"];
	        this.hours = source["hours"];
	    }
	}
	export class Column {
	    id: number;
	    name: string;
	    position: number;
	    color: string;
	    sort_default: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Column(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.position = source["position"];
	        this.color = source["color"];
	        this.sort_default = source["sort_default"];
	        this.created_at = source["created_at"];
	    }
	}
	export class DayHour {
	    date: string;
	    hours: number;
	
	    static createFrom(source: any = {}) {
	        return new DayHour(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.hours = source["hours"];
	    }
	}
	export class ExcessDay {
	    date: string;
	    total_hours: number;
	    excess_hours: number;
	
	    static createFrom(source: any = {}) {
	        return new ExcessDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.total_hours = source["total_hours"];
	        this.excess_hours = source["excess_hours"];
	    }
	}
	export class ExcessTask {
	    id: number;
	    title: string;
	    start_date: string;
	    end_date: string;
	    total_hours: number;
	    daily_avg: number;
	    excess_hours: number;
	
	    static createFrom(source: any = {}) {
	        return new ExcessTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.start_date = source["start_date"];
	        this.end_date = source["end_date"];
	        this.total_hours = source["total_hours"];
	        this.daily_avg = source["daily_avg"];
	        this.excess_hours = source["excess_hours"];
	    }
	}
	export class TopTask {
	    id: number;
	    title: string;
	    hours: number;
	
	    static createFrom(source: any = {}) {
	        return new TopTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.hours = source["hours"];
	    }
	}
	export class MetricsResponse {
	    total_hours: number;
	    daily_breakdown: DayHour[];
	    category_distribution: CategoryDist[];
	    top_5: TopTask[];
	    excess_tasks: ExcessTask[];
	    excess_days: ExcessDay[];
	
	    static createFrom(source: any = {}) {
	        return new MetricsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total_hours = source["total_hours"];
	        this.daily_breakdown = this.convertValues(source["daily_breakdown"], DayHour);
	        this.category_distribution = this.convertValues(source["category_distribution"], CategoryDist);
	        this.top_5 = this.convertValues(source["top_5"], TopTask);
	        this.excess_tasks = this.convertValues(source["excess_tasks"], ExcessTask);
	        this.excess_days = this.convertValues(source["excess_days"], ExcessDay);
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
	export class Task {
	    id: number;
	    title: string;
	    description: string;
	    column_id?: number;
	    category_id: number;
	    start_date: string;
	    end_date: string;
	    total_seconds: number;
	    position: number;
	    in_backlog: boolean;
	    archived: boolean;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.column_id = source["column_id"];
	        this.category_id = source["category_id"];
	        this.start_date = source["start_date"];
	        this.end_date = source["end_date"];
	        this.total_seconds = source["total_seconds"];
	        this.position = source["position"];
	        this.in_backlog = source["in_backlog"];
	        this.archived = source["archived"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class TaskChange {
	    id: number;
	    task_id: number;
	    change_type: string;
	    field?: string;
	    old_value?: string;
	    new_value?: string;
	    changed_at: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.task_id = source["task_id"];
	        this.change_type = source["change_type"];
	        this.field = source["field"];
	        this.old_value = source["old_value"];
	        this.new_value = source["new_value"];
	        this.changed_at = source["changed_at"];
	    }
	}
	export class TaskFilter {
	    date_from: string;
	    date_to: string;
	    search: string;
	    category_ids: number[];
	    columns: number[];
	    sort_by: string;
	    page: number;
	    page_size: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date_from = source["date_from"];
	        this.date_to = source["date_to"];
	        this.search = source["search"];
	        this.category_ids = source["category_ids"];
	        this.columns = source["columns"];
	        this.sort_by = source["sort_by"];
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	    }
	}
	export class TaskListResult {
	    tasks: BoardTask[];
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tasks = this.convertValues(source["tasks"], BoardTask);
	        this.total = source["total"];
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
	export class TimeEntry {
	    id: number;
	    task_id: number;
	    seconds: number;
	    work_date: string;
	    recorded_at: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new TimeEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.task_id = source["task_id"];
	        this.seconds = source["seconds"];
	        this.work_date = source["work_date"];
	        this.recorded_at = source["recorded_at"];
	        this.source = source["source"];
	    }
	}
	export class TimerDayPreview {
	    work_date: string;
	    active_ms: number;
	    seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new TimerDayPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.work_date = source["work_date"];
	        this.active_ms = source["active_ms"];
	        this.seconds = source["seconds"];
	    }
	}
	export class TimerSegment {
	    started_at_ms: number;
	    ended_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new TimerSegment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.started_at_ms = source["started_at_ms"];
	        this.ended_at_ms = source["ended_at_ms"];
	    }
	}
	export class TimerSessionPreview {
	    total_ms: number;
	    total_seconds: number;
	    days: TimerDayPreview[];
	
	    static createFrom(source: any = {}) {
	        return new TimerSessionPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total_ms = source["total_ms"];
	        this.total_seconds = source["total_seconds"];
	        this.days = this.convertValues(source["days"], TimerDayPreview);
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

