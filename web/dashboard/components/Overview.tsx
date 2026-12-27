// web/dashboard/components/Overview.tsx
"use client";

import { useEffect, useState } from "react";
import { fetchStatus } from "@/lib/api";
import { Snapshot } from "@/lib/types";
import { PieChart, Pie, Cell, ResponsiveContainer, Tooltip, Legend } from "recharts";
import { Activity, Cpu, MemoryStick, RefreshCw } from "lucide-react";

const COLORS = ["#3b82f6", "#22c55e", "#eab308"];

export default function Overview() {
  const [data, setData] = useState<Snapshot | null>(null);
  const [loading, setLoading] = useState(true);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);

  const loadData = async () => {
    setLoading(true);
    const status = await fetchStatus();
    setData(status);
    setLastUpdated(new Date());
    setLoading(false);
  };

  useEffect(() => {
    loadData();
    const interval = setInterval(loadData, 5000);
    return () => clearInterval(interval);
  }, []);

  if (loading && !data) {
    return <div className="flex items-center justify-center h-64 text-gray-400">Loading runtime state...</div>;
  }

  if (!data || !data.Runtime) {
    return <div className="p-4 bg-red-900/20 border border-red-800 rounded-lg text-red-400">Failed to connect to Goconcur API. Is the server running?</div>;
  }

  const r = data.Runtime;
  const chartData = [
    { name: "Runnable", value: r.GoroutinesRunnable },
    { name: "Running", value: r.GoroutinesRunning },
    { name: "Waiting", value: r.GoroutinesWaiting },
  ];

  const formatBytes = (bytes: number) => {
    if (bytes === 0) return "0 B";
    const k = 1024;
    const sizes = ["B", "KB", "MB", "GB"];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
  };

  const formatDuration = (nanos: number) => {
    const ms = nanos / 1_000_000;
    return `${ms.toFixed(2)} ms`;
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold">Runtime Overview</h2>
        <button 
          onClick={loadData} 
          className="flex items-center gap-2 px-3 py-1.5 bg-gray-800 hover:bg-gray-700 rounded-md text-sm transition-colors"
        >
          <RefreshCw className={`w-4 h-4 ${loading ? "animate-spin" : ""}`} />
          Refresh
        </button>
      </div>

      {lastUpdated && (
        <p className="text-xs text-gray-500">Last updated: {lastUpdated.toLocaleTimeString()}</p>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <MetricCard 
          icon={<Activity className="w-5 h-5 text-blue-400" />} 
          title="Total Goroutines" 
          value={r.GoroutinesTotal.toString()} 
        />
        <MetricCard 
          icon={<Cpu className="w-5 h-5 text-green-400" />} 
          title="GOMAXPROCS" 
          value={r.GOMAXPROCS.toString()} 
        />
        <MetricCard 
          icon={<MemoryStick className="w-5 h-5 text-purple-400" />} 
          title="Heap Alloc" 
          value={formatBytes(r.HeapAllocBytes)} 
        />
        <MetricCard 
          icon={<Activity className="w-5 h-5 text-yellow-400" />} 
          title="Heap Objects" 
          value={r.HeapObjects.toLocaleString()} 
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-gray-900 border border-gray-800 rounded-xl p-6">
          <h3 className="text-lg font-semibold mb-4">Goroutine State Distribution</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={chartData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={80}
                  paddingAngle={5}
                  dataKey="value"
                >
                  {chartData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip 
                  contentStyle={{ backgroundColor: "#1f2937", borderColor: "#374151", color: "#f3f4f6" }}
                  itemStyle={{ color: "#f3f4f6" }}
                />
                <Legend />
              </PieChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="bg-gray-900 border border-gray-800 rounded-xl p-6">
          <h3 className="text-lg font-semibold mb-4">System Information</h3>
          <div className="space-y-3 text-sm">
            <div className="flex justify-between py-2 border-b border-gray-800">
              <span className="text-gray-400">Application</span>
              <span className="font-mono">{data.Application.Name} v{data.Application.Version}</span>
            </div>
            <div className="flex justify-between py-2 border-b border-gray-800">
              <span className="text-gray-400">Go Version</span>
              <span className="font-mono">{data.Application.GoVersion}</span>
            </div>
            <div className="flex justify-between py-2 border-b border-gray-800">
              <span className="text-gray-400">Process ID</span>
              <span className="font-mono">{data.Application.PID}</span>
            </div>
            <div className="flex justify-between py-2 border-b border-gray-800">
              <span className="text-gray-400">Physical CPUs</span>
              <span className="font-mono">{r.NumCPU}</span>
            </div>
            <div className="flex justify-between py-2">
              <span className="text-gray-400">Collection Duration</span>
              <span className="font-mono">{formatDuration(data.Collection.CollectionDuration)}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

function MetricCard({ icon, title, value }: { icon: React.ReactNode; title: string; value: string }) {
  return (
    <div className="bg-gray-900 border border-gray-800 rounded-xl p-5 flex items-start gap-4">
      <div className="p-2 bg-gray-800 rounded-lg">{icon}</div>
      <div>
        <p className="text-sm text-gray-400">{title}</p>
        <p className="text-2xl font-bold mt-1">{value}</p>
      </div>
    </div>
  );
}