import React from 'react';

interface ScoreTrendProps {
  score: number;
}

const ScoreTrend: React.FC<ScoreTrendProps> = ({ score }) => {
  const clamped = Math.max(0, Math.min(100, score));
  const circumference = 2 * Math.PI * 52;
  const offset = circumference * (1 - clamped / 100);

  let stroke = '#10b981';
  let textClass = 'text-accent-emerald';
  let status = 'Excellent';

  if (clamped < 50) {
    stroke = '#f43f5e';
    textClass = 'text-accent-rose';
    status = 'Critical';
  } else if (clamped < 80) {
    stroke = '#f59e0b';
    textClass = 'text-accent-amber';
    status = 'Needs work';
  }

  return (
    <div className="h-full p-6 rounded-xl border border-ink-700 bg-ink-900 flex flex-col items-center justify-center gap-3">
      <h2 className="text-xs font-medium text-ink-500 uppercase tracking-wider">Health Score</h2>

      <div className="relative w-32 h-32">
        <svg viewBox="0 0 120 120" className="w-32 h-32 -rotate-90" aria-hidden="true">
          <circle cx="60" cy="60" r="52" fill="none" stroke="#27272a" strokeWidth="10" />
          <circle
            cx="60"
            cy="60"
            r="52"
            fill="none"
            stroke={stroke}
            strokeWidth="10"
            strokeLinecap="round"
            strokeDasharray={circumference}
            strokeDashoffset={offset}
          />
        </svg>
        <div className="absolute inset-0 flex flex-col items-center justify-center font-mono">
          <span className={`text-4xl font-bold leading-none ${textClass}`}>{clamped}</span>
          <span className="text-[11px] text-ink-500 mt-1">/ 100</span>
        </div>
      </div>

      <span className={`text-xs font-semibold uppercase tracking-wider ${textClass}`}>{status}</span>
    </div>
  );
};

export default ScoreTrend;
