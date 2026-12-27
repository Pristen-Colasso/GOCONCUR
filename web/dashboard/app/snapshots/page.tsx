"use client";

import { useEffect, useState } from "react";
import { fetchSnapshots } from "@/lib/api";
import { SnapshotSummary } from "@/lib/types";
import Link from "next/link";

export default function SnapshotsPage() {
  const [snapshots, setSnapshots] = useState<SnapshotSummary[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const load = async () => {
      const data = await fetchSnapshots();
      setSnapshots(data);
      setLoading(false);
    };
    load();
  }, []);

  if (loading) {
    return <div className="flex items-center justify-center h-64 text-gray-400">Loading snapshots...</div>;
  }

  if (snapshots.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center h-64 bg-gray-900 border border-gray-800 rounded-xl">
        <p className="text-gray-400">No snapshots found.</p>
        <p className="text-sm text-gray-500 mt-2">Run <code className="bg-gray-800 px-2 py-1 rounded">goconcur snapshot capture</code> to create one.</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">Snapshot History</h2>
      <div className="bg-gray-900 border border-gray-800 rounded-xl overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-800/50">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">ID</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">Timestamp</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">Go Version</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-400 uppercase tracking-wider">Goroutines</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-800">
            {snapshots.map((snap) => (
              <tr key={snap.ID} className="hover:bg-gray-800/30 transition-colors">
                <td className="px-6 py-4 text-sm font-mono text-blue-400">
                  <Link href={`/snapshots/${snap.ID}`} className="hover:underline">
                    {snap.ID}
                  </Link>
                </td>
                <td className="px-6 py-4 text-sm text-gray-300">
                  {new Date(snap.Timestamp).toLocaleString()}
                </td>
                <td className="px-6 py-4 text-sm font-mono text-gray-300">{snap.GoVersion}</td>
                <td className="px-6 py-4 text-sm text-gray-300">{snap.GoroutinesTotal}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}