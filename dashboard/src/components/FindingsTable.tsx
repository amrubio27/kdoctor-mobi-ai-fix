import React, { useState, useMemo } from 'react';
import { Search, ChevronDown, ChevronUp, Check, Copy } from 'lucide-react';
import type { Finding } from '../types';

interface FindingsTableProps {
  findings: Finding[];
}

type SortField = 'severity' | 'cluster' | 'rule' | 'file';
type SortOrder = 'asc' | 'desc';

const SeverityBadge = ({ severity }: { severity: string }) => {
  if (severity === 'error') {
    return <span className="px-2 py-0.5 text-[11px] font-semibold uppercase rounded-full bg-accent-rose/15 text-accent-rose">Error</span>;
  }
  if (severity === 'warning') {
    return <span className="px-2 py-0.5 text-[11px] font-semibold uppercase rounded-full bg-accent-amber/15 text-accent-amber">Warn</span>;
  }
  return <span className="px-2 py-0.5 text-[11px] font-semibold uppercase rounded-full bg-accent-sky/15 text-accent-sky">Info</span>;
};

const FindingsTable: React.FC<FindingsTableProps> = ({ findings }) => {
  const [searchTerm, setSearchTerm] = useState('');
  const [severityFilter, setSeverityFilter] = useState<'all' | 'error' | 'warning' | 'info'>('all');
  const [clusterFilter, setClusterFilter] = useState<string>('all');
  const [sortField, setSortField] = useState<SortField>('severity');
  const [sortOrder, setSortOrder] = useState<SortOrder>('asc');
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const clusters = useMemo(() => {
    const counts = new Map<string, number>();
    findings.forEach((f) => counts.set(f.cluster, (counts.get(f.cluster) ?? 0) + 1));
    return Array.from(counts.entries()).sort((a, b) => b[1] - a[1]);
  }, [findings]);

  const handleSort = (field: SortField) => {
    if (sortField === field) {
      setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc');
    } else {
      setSortField(field);
      setSortOrder('asc');
    }
  };

  const handleCopy = (loc: string, key: string) => {
    if (!navigator.clipboard) return;
    navigator.clipboard.writeText(loc).then(() => {
      setCopiedKey(key);
      setTimeout(() => setCopiedKey(null), 1200);
    });
  };

  const filteredAndSorted = useMemo(() => {
    const severityWeight = { error: 0, warning: 1, info: 2 };
    const q = searchTerm.trim().toLowerCase();

    const result = findings.filter((f) => {
      if (severityFilter !== 'all' && f.severity !== severityFilter) return false;
      if (clusterFilter !== 'all' && f.cluster !== clusterFilter) return false;
      if (!q) return true;
      return (
        f.message.toLowerCase().includes(q) ||
        f.file.toLowerCase().includes(q) ||
        f.id.toLowerCase().includes(q) ||
        f.rule.toLowerCase().includes(q) ||
        f.cluster.toLowerCase().includes(q)
      );
    });

    result.sort((a, b) => {
      const comparison =
        sortField === 'severity'
          ? severityWeight[a.severity] - severityWeight[b.severity]
          : a[sortField].localeCompare(b[sortField]);
      return sortOrder === 'asc' ? comparison : -comparison;
    });

    return result;
  }, [findings, searchTerm, severityFilter, clusterFilter, sortField, sortOrder]);

  const pillClass = (active: boolean) =>
    `px-2.5 py-1 rounded-full text-xs font-medium border transition-colors cursor-pointer ${
      active
        ? 'bg-white text-ink-950 border-white'
        : 'bg-ink-950 text-ink-400 border-ink-700 hover:text-white'
    }`;

  return (
    <div className="bg-ink-900 border border-ink-700 rounded-xl overflow-hidden flex flex-col">
      <div className="p-4 border-b border-ink-700 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-1.5">
            <h3 className="text-sm font-semibold text-white mr-2">Findings ({filteredAndSorted.length})</h3>
            {(['all', 'error', 'warning', 'info'] as const).map((sev) => (
              <button
                key={sev}
                type="button"
                className={pillClass(severityFilter === sev)}
                onClick={() => setSeverityFilter(sev)}
              >
                {sev === 'all' ? 'All' : sev}
              </button>
            ))}
          </div>

          <div className="relative">
            <Search className="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-ink-500" />
            <input
              type="text"
              placeholder="Search rule, file, message..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="bg-ink-950 border border-ink-700 rounded-lg pl-8 pr-3 py-1.5 text-xs text-zinc-100 focus:outline-none focus:border-ink-500 w-64"
            />
          </div>
        </div>

        {clusters.length > 0 && (
          <div className="flex flex-wrap gap-1.5">
            <button type="button" className={pillClass(clusterFilter === 'all')} onClick={() => setClusterFilter('all')}>
              All clusters
            </button>
            {clusters.map(([name, count]) => (
              <button key={name} type="button" className={pillClass(clusterFilter === name)} onClick={() => setClusterFilter(name)}>
                {name} ({count})
              </button>
            ))}
          </div>
        )}
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-sm whitespace-nowrap">
          <thead className="bg-ink-950 text-ink-500 border-b border-ink-700 uppercase text-[11px] font-medium">
            <tr>
              <th className="px-4 py-2.5 cursor-pointer hover:text-white" onClick={() => handleSort('severity')}>
                <div className="flex items-center gap-1">Severity {sortField === 'severity' && (sortOrder === 'asc' ? <ChevronUp className="w-3 h-3" /> : <ChevronDown className="w-3 h-3" />)}</div>
              </th>
              <th className="px-4 py-2.5 cursor-pointer hover:text-white" onClick={() => handleSort('rule')}>
                <div className="flex items-center gap-1">Rule {sortField === 'rule' && (sortOrder === 'asc' ? <ChevronUp className="w-3 h-3" /> : <ChevronDown className="w-3 h-3" />)}</div>
              </th>
              <th className="px-4 py-2.5 cursor-pointer hover:text-white" onClick={() => handleSort('cluster')}>
                <div className="flex items-center gap-1">Cluster {sortField === 'cluster' && (sortOrder === 'asc' ? <ChevronUp className="w-3 h-3" /> : <ChevronDown className="w-3 h-3" />)}</div>
              </th>
              <th className="px-4 py-2.5 cursor-pointer hover:text-white" onClick={() => handleSort('file')}>
                <div className="flex items-center gap-1">Location {sortField === 'file' && (sortOrder === 'asc' ? <ChevronUp className="w-3 h-3" /> : <ChevronDown className="w-3 h-3" />)}</div>
              </th>
              <th className="px-4 py-2.5 w-full">Message & Hint</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-ink-800">
            {filteredAndSorted.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-4 py-8 text-center text-ink-500 text-xs">
                  No findings matched your filters.
                </td>
              </tr>
            ) : (
              filteredAndSorted.map((f, i) => {
                const key = `${f.id}-${f.file}-${f.line}-${i}`;
                const loc = `${f.file}:${f.line}`;
                return (
                  <tr key={key} className="hover:bg-ink-800/50 transition-colors">
                    <td className="px-4 py-3 align-top"><SeverityBadge severity={f.severity} /></td>
                    <td className="px-4 py-3 align-top font-mono text-xs text-zinc-200">{f.id || f.rule}</td>
                    <td className="px-4 py-3 align-top text-xs text-ink-400">{f.cluster}</td>
                    <td className="px-4 py-3 align-top">
                      <button
                        type="button"
                        onClick={() => handleCopy(loc, key)}
                        className="flex items-center gap-1.5 font-mono text-xs text-ink-400 hover:text-white transition-colors"
                        title={`Copy ${loc}`}
                      >
                        <span className="max-w-[200px] truncate">{f.file.split('/').pop()}:{f.line}</span>
                        {copiedKey === key ? <Check className="w-3 h-3 text-accent-emerald" /> : <Copy className="w-3 h-3 opacity-60" />}
                      </button>
                    </td>
                    <td className="px-4 py-3 align-top whitespace-normal min-w-[280px]">
                      <div className="text-xs text-ink-300 leading-relaxed">{f.message}</div>
                      {f.fixHint && (
                        <div className="mt-1.5 pl-2.5 border-l-2 border-accent-emerald text-[11px] text-ink-400 leading-relaxed">
                          {f.fixHint}
                        </div>
                      )}
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};

export default FindingsTable;
