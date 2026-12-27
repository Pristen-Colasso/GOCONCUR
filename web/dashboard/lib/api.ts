// web/dashboard/lib/api.ts
import { Snapshot, Finding, SnapshotSummary } from "./types";

const API_BASE = process.env.NEXT_PUBLIC_GOCONCUR_API || "http://localhost:8080";

export async function fetchStatus(): Promise<Snapshot | null> {
  try {
    const res = await fetch(`${API_BASE}/api/v1/status`, { cache: "no-store" });
    if (!res.ok) throw new Error("Failed to fetch status");
    return res.json();
  } catch (error) {
    console.error("API Error:", error);
    return null;
  }
}

export async function fetchDiagnostics(): Promise<Finding[]> {
  try {
    const res = await fetch(`${API_BASE}/api/v1/diagnose`, { cache: "no-store" });
    if (!res.ok) throw new Error("Failed to fetch diagnostics");
    return res.json();
  } catch (error) {
    console.error("API Error:", error);
    return [];
  }
}

export async function fetchSnapshots(): Promise<SnapshotSummary[]> {
  try {
    const res = await fetch(`${API_BASE}/api/v1/snapshots`, { cache: "no-store" });
    if (!res.ok) throw new Error("Failed to fetch snapshots");
    return res.json();
  } catch (error) {
    console.error("API Error:", error);
    return [];
  }
}

export async function fetchSnapshot(id: string): Promise<Snapshot | null> {
  try {
    const res = await fetch(`${API_BASE}/api/v1/snapshots/${id}`, { cache: "no-store" });
    if (!res.ok) throw new Error("Failed to fetch snapshot");
    return res.json();
  } catch (error) {
    console.error("API Error:", error);
    return null;
  }
}