import React from 'react';
import { ArrowLeft, AlertTriangle } from 'lucide-react';
import type { KDoctorReport } from '../types';
import ScoreTrend from './ScoreTrend';
import ClusterCharts from './ClusterCharts';
import FindingsTable from './FindingsTable';

interface DashboardProps {
  report: KDoctorReport;
  onReset: () => void;
}

const Dashboard: React.FC<DashboardProps> = ({ report, onReset }) => {
  return (
    <div className="min-h-screen bg-ink-950 text-zinc-100">
      <header className="sticky top-0 z-50 bg-ink-950/90 backdrop-blur border-b border-ink-700 px-6 py-3.5">
        <div className="max-w-6xl mx-auto flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={onReset}
              className="p-1.5 hover:bg-ink-800 rounded-lg transition-colors text-ink-400 hover:text-white"
              title="Upload another report"
            >
              <ArrowLeft className="w-4 h-4" />
            </button>
            <div>
              <div className="flex items-baseline gap-2.5">
                <h1 className="text-base font-semibold tracking-tight text-white">kdoctor</h1>
                <span className="text-xs font-mono text-ink-500">
                  {report.projectType}
                  {report.rulesTotal ? ` · ${report.rulesEvaluated ?? 0}/${report.rulesTotal} rules` : ''}
                  {` · v${report.schemaVersion}`}
                </span>
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2 text-xs font-mono">
            <span className="px-2.5 py-1 rounded-md bg-ink-900 border border-ink-700 text-accent-rose">
              {report.summary.errors} errors
            </span>
            <span className="px-2.5 py-1 rounded-md bg-ink-900 border border-ink-700 text-accent-amber">
              {report.summary.warnings} warnings
            </span>
            <span className="px-2.5 py-1 rounded-md bg-ink-900 border border-ink-700 text-accent-sky">
              {report.summary.info} info
            </span>
          </div>
        </div>
      </header>

      <main className="max-w-6xl mx-auto p-6 space-y-6">
        {report.degraded && (
          <div className="flex items-start gap-3 p-4 rounded-xl border border-accent-amber/40 bg-accent-amber/10 text-sm">
            <AlertTriangle className="w-5 h-5 text-accent-amber shrink-0 mt-0.5" />
            <div>
              <p className="font-medium text-white">
                Partial scan: {report.rulesEvaluated ?? 0} of {report.rulesTotal ?? 0} active rules evaluated.
              </p>
              {report.degradedReason && (
                <p className="text-xs font-mono text-ink-400 mt-1">{report.degradedReason}</p>
              )}
            </div>
          </div>
        )}

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          <div className="lg:col-span-1">
            <ScoreTrend score={report.healthScore} />
          </div>
          <div className="lg:col-span-2">
            <ClusterCharts findings={report.findings} />
          </div>
        </div>

        <FindingsTable findings={report.findings} />
      </main>
    </div>
  );
};

export default Dashboard;
