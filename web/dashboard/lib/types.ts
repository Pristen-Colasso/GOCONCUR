// web/dashboard/lib/types.ts

export interface RuntimeMetrics {
  CollectionTime: string;
  CollectionDuration: number; // nanoseconds
  NumCPU: number;
  GOMAXPROCS: number;
  GoroutinesTotal: number;
  GoroutinesRunnable: number;
  GoroutinesRunning: number;
  GoroutinesWaiting: number;
  HeapAllocBytes: number;
  HeapObjects: number;
}

export interface StackFrame {
  Function: string;
  File: string;
  Line: number;
}

export interface StackSignature {
  ID: string;
  Count: number;
  Frames: StackFrame[];
}

export interface MutexContention {
  ID: string;
  Count: number;
  Frames: StackFrame[];
}

export interface BlockContention {
  ID: string;
  DurationNanos: number;
  Frames: StackFrame[];
}

export interface ApplicationInfo {
  Name: string;
  Version: string;
  GoVersion: string;
  PID: number;
}

export interface CollectionMetadata {
  CollectionDuration: number; // nanoseconds
  CollectorVersion: string;
  Errors: string[];
}

export interface GoroutineProfile {
  CaptureTime: string;
  DebugLevel: number;
  Data: string; // base64 encoded
  Err: string | null;
}

export interface Snapshot {
  ID: string;
  Timestamp: string;
  Application: ApplicationInfo;
  Runtime: RuntimeMetrics | null;
  GoroutineProfile: GoroutineProfile | null;
  MutexProfile: any | null;
  BlockProfile: any | null;
  AnalyzedStacks: StackSignature[];
  MutexContentions: MutexContention[];
  BlockContentions: BlockContention[];
  Collection: CollectionMetadata;
}

export interface Finding {
  ID: string;
  Title: string;
  Severity: "info" | "warning" | "high" | "critical";
  Confidence: "low" | "medium" | "high";
  Description: string;
  WhyItMatters: string;
  Evidence: string[];
  SnapshotIDs: string[];
  RelatedSignatureIDs: string[];
  SuggestedInvestigation: string;
  Limitations: string;
  RuleName: string;
  Timestamp: string;
}

export interface SnapshotSummary {
  ID: string;
  Timestamp: string;
  GoVersion: string;
  GoroutinesTotal: number;
}