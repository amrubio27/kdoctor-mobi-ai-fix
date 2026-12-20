import React, { useMemo } from 'react';
import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer } from 'recharts';
import type { Finding } from '../types';

interface ClusterChartsProps {
  findings: Finding[];
}

const COLORS = {
  error: '#f43f5e',
  warning: '#f59e0b',
  info: '#38bdf8',
};

const ClusterCharts: React.FC<ClusterChartsProps> = ({ findings }) => {
  const data = useMemo(() => {
    const counts: Record<string, { cluster: string; error: number; warning: number; info: number; total: number }> = {};
    findings.forEach((f) => {
      if (!counts[f.cluster]) {
        counts[f.cluster] = { cluster: f.cluster, error: 0, warning: 0, info: 0, total: 0 };
      }
      counts[f.cluster][f.severity]++;
      counts[f.cluster].total++;
    });
    return Object.values(counts).sort((a, b) => b.total - a.total);
  }, [findings]);

  if (data.length === 0) {
    return (
      <div className="h-full bg-ink-900 border border-ink-700 rounded-xl p-6 flex items-center justify-center">
        <p className="text-ink-500 text-sm">No findings to chart.</p>
      </div>
    );
  }

  return (
    <div className="h-full bg-ink-900 border border-ink-700 rounded-xl p-5 flex flex-col">
      <h3 className="text-xs font-medium text-ink-500 uppercase tracking-wider mb-4">Issues by Cluster</h3>

      <div className="flex-1 min-h-[220px]">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={data} layout="vertical" margin={{ top: 0, right: 20, left: 10, bottom: 0 }}>
            <XAxis type="number" stroke="#3f3f46" tick={{ fill: '#71717a', fontSize: 11 }} />
            <YAxis
              dataKey="cluster"
              type="category"
              stroke="#3f3f46"
              tick={{ fill: '#d4d4d8', fontSize: 12 }}
              width={150}
            />
            <Tooltip
              cursor={{ fill: 'rgba(255,255,255,0.03)' }}
              contentStyle={{ backgroundColor: '#111113', border: '1px solid #27272a', borderRadius: '8px', color: '#fafafa', fontSize: 12 }}
              itemStyle={{ color: '#fafafa' }}
            />
            <Bar dataKey="error" stackId="a" fill={COLORS.error} name="Errors" barSize={18} />
            <Bar dataKey="warning" stackId="a" fill={COLORS.warning} name="Warnings" />
            <Bar dataKey="info" stackId="a" fill={COLORS.info} name="Info" radius={[0, 4, 4, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};

export default ClusterCharts;
