// web/dashboard/components/Diagnostics.tsx
"use client";

import { useEffect, useState } from "react";
import { fetchDiagnostics } from "@/lib/api";
import { Finding } from "@/lib/types";
import { AlertTriangle, Info, CheckCircle, AlertCircle, ChevronDown, ChevronUp } from "lucide-react";

export default function Diagnostics() {
  const [findings, setFindings] = useState<Finding[]>([]);
  const [loading, setLoading] = useState(true);
  const [expandedId, setExpandedId] = useState<string | null>(null);

  useEffect(() => {
    const load = async () => {
      const data = await fetchDiagnostics();
      setFindings(data);
      setLoading(false);
    };
    load();
  }, []);

  if (loading) {
    return <div className="flex items-center justify-center h-64 text-gray-400">Analyzing snapshots...</div>;
  }

  if (findings.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center h-64 bg-gray-900 border border-gray-800 rounded-xl">
        <CheckCircle className="w-12 h-12 text-green-500 mb-4" />
        <h3 className="text-xl font-semibold">No Suspicious Patterns Detected</h3>
        <p className="text-gray-400 mt-2">The diagnostic engine found no anomalies in the captured snapshots.</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold">Diagnostic Findings</h2>
        <span className="px-3 py-1 bg-yellow-900/30 text-yellow-400 border border-yellow-800 rounded-full text-sm font-medium">
          {findings.length} Finding{findings.length !== 1 ? "s" : ""}
        </span>
      </div>

      <div className="space-y-4">
        {findings.map((finding) => (
          <div 
            key={finding.ID} 
            className="bg-gray-900 border border-gray-800 rounded-xl overflow-hidden"
          >
            <button
              onClick={() => setExpandedId(expandedId === finding.ID ? null : finding.ID)}
              className="w-full px-6 py-4 flex items-center justify-between hover:bg-gray-800/50 transition-colors text-left"
            >
              <div className="flex items-center gap-4">
                {getSeverityIcon(finding.Severity)}
                <div>
                  <h3 className="font-semibold text-lg">{finding.Title}</h3>
                  <p className="text-sm text-gray-400 mt-1">
                    Rule: <span className="font-mono text-gray-300">{finding.RuleName}</span> • Confidence: {finding.Confidence}
                  </p>
                </div>
              </div>
              {expandedId === finding.ID ? <ChevronUp className="w-5 h-5 text-gray-400" /> : <ChevronDown className="w-5 h-5 text-gray-400" />}
            </button>

            {expandedId === finding.ID && (
              <div className="px-6 pb-6 pt-2 border-t border-gray-800 space-y-4 text-sm">
                <div>
                  <h4 className="font-semibold text-gray-300 mb-1">Description</h4>
                  <p className="text-gray-400">{finding.Description}</p>
                </div>
                
                <div>
                  <h4 className="font-semibold text-gray-300 mb-1">Why it matters</h4>
                  <p className="text-gray-400">{finding.WhyItMatters}</p>
                </div>

                <div>
                  <h4 className="font-semibold text-gray-300 mb-2">Evidence</h4>
                  <ul className="list-disc list-inside space-y-1 text-gray-400">
                    {finding.Evidence.map((ev, i) => (
                      <li key={i}>{ev}</li>
                    ))}
                  </ul>
                </div>

                <div className="bg-blue-900/20 border border-blue-800 rounded-lg p-4">
                  <h4 className="font-semibold text-blue-300 mb-1">Suggested Investigation</h4>
                  <p className="text-blue-200/80">{finding.SuggestedInvestigation}</p>
                </div>

                <div className="text-xs text-gray-500 italic">
                  Limitations: {finding.Limitations}
                </div>
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

function getSeverityIcon(severity: string) {
  switch (severity) {
    case "critical": return <AlertCircle className="w-6 h-6 text-red-500" />;
    case "high": return <AlertTriangle className="w-6 h-6 text-orange-500" />;
    case "warning": return <AlertTriangle className="w-6 h-6 text-yellow-500" />;
    case "info": return <Info className="w-6 h-6 text-blue-500" />;
    default: return <Info className="w-6 h-6 text-gray-500" />;
  }
}