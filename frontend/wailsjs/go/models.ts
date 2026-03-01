export namespace app {
	
	export class ConnectionResult {
	    ok: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	    }
	}
	export class Settings {
	    baseUrl: string;
	    hasToken: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.baseUrl = source["baseUrl"];
	        this.hasToken = source["hasToken"];
	    }
	}

}

export namespace models {
	
	export class ClutchIndicator {
	    clutchMatches: number;
	    clutchMatchesWithResult: number;
	    winRate: number;
	
	    static createFrom(source: any = {}) {
	        return new ClutchIndicator(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.clutchMatches = source["clutchMatches"];
	        this.clutchMatchesWithResult = source["clutchMatchesWithResult"];
	        this.winRate = source["winRate"];
	    }
	}
	export class ComposureBucket {
	    winRate: number;
	    avgRushingIndex: number;
	    avgComposure: number;
	    sessions: number;
	    matches: number;
	
	    static createFrom(source: any = {}) {
	        return new ComposureBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.winRate = source["winRate"];
	        this.avgRushingIndex = source["avgRushingIndex"];
	        this.avgComposure = source["avgComposure"];
	        this.sessions = source["sessions"];
	        this.matches = source["matches"];
	    }
	}
	export class ComposureThresholds {
	    low: ComposureBucket;
	    mid: ComposureBucket;
	    high: ComposureBucket;
	
	    static createFrom(source: any = {}) {
	        return new ComposureThresholds(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.low = this.convertValues(source["low"], ComposureBucket);
	        this.mid = this.convertValues(source["mid"], ComposureBucket);
	        this.high = this.convertValues(source["high"], ComposureBucket);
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
	export class CorrelationItem {
	    label: string;
	    coefficient?: number;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.coefficient = source["coefficient"];
	    }
	}
	export class FatigueSignal {
	    adjacentDayPairs: number;
	    avgNextDayRushingDelta: number;
	    avgNextDayComposureDelta: number;
	    weekendPairs: number;
	    saturdayToSundayRushing?: number;
	
	    static createFrom(source: any = {}) {
	        return new FatigueSignal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.adjacentDayPairs = source["adjacentDayPairs"];
	        this.avgNextDayRushingDelta = source["avgNextDayRushingDelta"];
	        this.avgNextDayComposureDelta = source["avgNextDayComposureDelta"];
	        this.weekendPairs = source["weekendPairs"];
	        this.saturdayToSundayRushing = source["saturdayToSundayRushing"];
	    }
	}
	export class VolatilityPoint {
	    // Go type: time
	    weekStartDate: any;
	    composureStdDev: number;
	    rushingStdDev: number;
	    sessions: number;
	
	    static createFrom(source: any = {}) {
	        return new VolatilityPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.weekStartDate = this.convertValues(source["weekStartDate"], null);
	        this.composureStdDev = source["composureStdDev"];
	        this.rushingStdDev = source["rushingStdDev"];
	        this.sessions = source["sessions"];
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
	export class OpponentShift {
	    opponentName: string;
	    matches: number;
	    avgRushingIndex: number;
	    avgComposure: number;
	    avgSetDifferential: number;
	    rushingSlope: number;
	    composureSlope: number;
	
	    static createFrom(source: any = {}) {
	        return new OpponentShift(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.opponentName = source["opponentName"];
	        this.matches = source["matches"];
	        this.avgRushingIndex = source["avgRushingIndex"];
	        this.avgComposure = source["avgComposure"];
	        this.avgSetDifferential = source["avgSetDifferential"];
	        this.rushingSlope = source["rushingSlope"];
	        this.composureSlope = source["composureSlope"];
	    }
	}
	export class DeepTrendPoint {
	    // Go type: time
	    bucketStartDate: any;
	    value: number;
	    sessions: number;
	
	    static createFrom(source: any = {}) {
	        return new DeepTrendPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bucketStartDate = this.convertValues(source["bucketStartDate"], null);
	        this.value = source["value"];
	        this.sessions = source["sessions"];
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
	export class FocusBucket {
	    avgRushingIndex: number;
	    winRate: number;
	    sessions: number;
	    matches: number;
	
	    static createFrom(source: any = {}) {
	        return new FocusBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.avgRushingIndex = source["avgRushingIndex"];
	        this.winRate = source["winRate"];
	        this.sessions = source["sessions"];
	        this.matches = source["matches"];
	    }
	}
	export class FocusAdherence {
	    yes: FocusBucket;
	    partial: FocusBucket;
	    no: FocusBucket;
	
	    static createFrom(source: any = {}) {
	        return new FocusAdherence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.yes = this.convertValues(source["yes"], FocusBucket);
	        this.partial = this.convertValues(source["partial"], FocusBucket);
	        this.no = this.convertValues(source["no"], FocusBucket);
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
	export class DriftBucket {
	    sessions: number;
	    matches: number;
	    avgRushingIndex: number;
	    avgComposure: number;
	    winRate: number;
	
	    static createFrom(source: any = {}) {
	        return new DriftBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessions = source["sessions"];
	        this.matches = source["matches"];
	        this.avgRushingIndex = source["avgRushingIndex"];
	        this.avgComposure = source["avgComposure"];
	        this.winRate = source["winRate"];
	    }
	}
	export class MatchVsClassDrift {
	    class: DriftBucket;
	    match: DriftBucket;
	    deltaRushingIndex: number;
	    deltaComposure: number;
	
	    static createFrom(source: any = {}) {
	        return new MatchVsClassDrift(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.class = this.convertValues(source["class"], DriftBucket);
	        this.match = this.convertValues(source["match"], DriftBucket);
	        this.deltaRushingIndex = source["deltaRushingIndex"];
	        this.deltaComposure = source["deltaComposure"];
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
	export class DeepAnalysisResponse {
	    matchVsClassBehavioralDrift: MatchVsClassDrift;
	    composureThresholdAnalysis: ComposureThresholds;
	    focusAdherenceImpact: FocusAdherence;
	    rallyDensityTrend: DeepTrendPoint[];
	    directionChangesTrend: DeepTrendPoint[];
	    setDifferentialTrend: DeepTrendPoint[];
	    opponentBehavioralShift: OpponentShift[];
	    weeklyVolatility: VolatilityPoint[];
	    clutchIndicator: ClutchIndicator;
	    fatigueSignal: FatigueSignal;
	
	    static createFrom(source: any = {}) {
	        return new DeepAnalysisResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.matchVsClassBehavioralDrift = this.convertValues(source["matchVsClassBehavioralDrift"], MatchVsClassDrift);
	        this.composureThresholdAnalysis = this.convertValues(source["composureThresholdAnalysis"], ComposureThresholds);
	        this.focusAdherenceImpact = this.convertValues(source["focusAdherenceImpact"], FocusAdherence);
	        this.rallyDensityTrend = this.convertValues(source["rallyDensityTrend"], DeepTrendPoint);
	        this.directionChangesTrend = this.convertValues(source["directionChangesTrend"], DeepTrendPoint);
	        this.setDifferentialTrend = this.convertValues(source["setDifferentialTrend"], DeepTrendPoint);
	        this.opponentBehavioralShift = this.convertValues(source["opponentBehavioralShift"], OpponentShift);
	        this.weeklyVolatility = this.convertValues(source["weeklyVolatility"], VolatilityPoint);
	        this.clutchIndicator = this.convertValues(source["clutchIndicator"], ClutchIndicator);
	        this.fatigueSignal = this.convertValues(source["fatigueSignal"], FatigueSignal);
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
	
	
	
	
	
	
	export class Opponent {
	    id: string;
	    identityKey: string;
	    name: string;
	    dominantHand?: string;
	    playStyle?: string;
	    notes?: string;
	    // Go type: time
	    createdAt?: any;
	    // Go type: time
	    updatedAt: any;
	    // Go type: time
	    deletedAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new Opponent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.identityKey = source["identityKey"];
	        this.name = source["name"];
	        this.dominantHand = source["dominantHand"];
	        this.playStyle = source["playStyle"];
	        this.notes = source["notes"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.deletedAt = this.convertValues(source["deletedAt"], null);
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
	export class SessionDigest {
	    id: string;
	    // Go type: time
	    startedAt: any;
	    opponentId: string;
	    opponent: string;
	    sessionName: string;
	    result: string;
	    setDifferential: number;
	    composure: number;
	    rushingIndex: number;
	    overallRate: number;
	
	    static createFrom(source: any = {}) {
	        return new SessionDigest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.opponentId = source["opponentId"];
	        this.opponent = source["opponent"];
	        this.sessionName = source["sessionName"];
	        this.result = source["result"];
	        this.setDifferential = source["setDifferential"];
	        this.composure = source["composure"];
	        this.rushingIndex = source["rushingIndex"];
	        this.overallRate = source["overallRate"];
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
	export class OpponentAnalysis {
	    opponent: Opponent;
	    lastMatches: SessionDigest[];
	    winRate: number;
	
	    static createFrom(source: any = {}) {
	        return new OpponentAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.opponent = this.convertValues(source["opponent"], Opponent);
	        this.lastMatches = this.convertValues(source["lastMatches"], SessionDigest);
	        this.winRate = source["winRate"];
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
	
	export class OverviewResponse {
	    // Go type: time
	    generatedAt: any;
	    totalSessions: number;
	    totalMatches: number;
	    winRate: number;
	    avgRushingIndex: number;
	    avgSessionScore: number;
	    composureSlope: number;
	    rushingSlope: number;
	    recentSessions: SessionDigest[];
	
	    static createFrom(source: any = {}) {
	        return new OverviewResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generatedAt = this.convertValues(source["generatedAt"], null);
	        this.totalSessions = source["totalSessions"];
	        this.totalMatches = source["totalMatches"];
	        this.winRate = source["winRate"];
	        this.avgRushingIndex = source["avgRushingIndex"];
	        this.avgSessionScore = source["avgSessionScore"];
	        this.composureSlope = source["composureSlope"];
	        this.rushingSlope = source["rushingSlope"];
	        this.recentSessions = this.convertValues(source["recentSessions"], SessionDigest);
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
	export class Session {
	    id: string;
	    userId?: string;
	    opponentId?: string;
	    sessionName: string;
	    sessionType: string;
	    // Go type: time
	    date: any;
	    durationMinutes: number;
	    rushedShots: number;
	    unforcedErrors: number;
	    longRallies: number;
	    directionChanges: number;
	    composure: number;
	    focusText?: string;
	    followedFocus?: string;
	    isMatchWin?: boolean;
	    notes?: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    // Go type: time
	    deletedAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new Session(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userId = source["userId"];
	        this.opponentId = source["opponentId"];
	        this.sessionName = source["sessionName"];
	        this.sessionType = source["sessionType"];
	        this.date = this.convertValues(source["date"], null);
	        this.durationMinutes = source["durationMinutes"];
	        this.rushedShots = source["rushedShots"];
	        this.unforcedErrors = source["unforcedErrors"];
	        this.longRallies = source["longRallies"];
	        this.directionChanges = source["directionChanges"];
	        this.composure = source["composure"];
	        this.focusText = source["focusText"];
	        this.followedFocus = source["followedFocus"];
	        this.isMatchWin = source["isMatchWin"];
	        this.notes = source["notes"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.deletedAt = this.convertValues(source["deletedAt"], null);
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
	
	export class SyncPushResponse {
	    applied: number;
	    ignored: number;
	
	    static createFrom(source: any = {}) {
	        return new SyncPushResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.applied = source["applied"];
	        this.ignored = source["ignored"];
	    }
	}
	export class TrendPoint {
	    date: string;
	    value: number;
	
	    static createFrom(source: any = {}) {
	        return new TrendPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.value = source["value"];
	    }
	}
	export class TrendSeries {
	    metric: string;
	    points: TrendPoint[];
	
	    static createFrom(source: any = {}) {
	        return new TrendSeries(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.metric = source["metric"];
	        this.points = this.convertValues(source["points"], TrendPoint);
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

