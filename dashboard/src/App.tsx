import React, { useState, useCallback } from 'react';
import { UploadCloud, FileJson, Sparkles } from 'lucide-react';
import type { KDoctorReport } from './types';
import Dashboard from './components/Dashboard';

function App() {
  const [report, setReport] = useState<KDoctorReport | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isDragging, setIsDragging] = useState(false);

  const loadJson = (json: unknown) => {
    const candidate = json as Partial<KDoctorReport> | null;
    if (candidate && candidate.schemaVersion && typeof candidate.healthScore === 'number') {
      setReport(candidate as KDoctorReport);
      setError(null);
      return;
    }
    setError('Invalid report format. Expected a JSON file produced by kdoctor scan --json.');
  };

  const handleFileUpload = (file: File) => {
    const reader = new FileReader();
    reader.onload = (e) => {
      try {
        loadJson(JSON.parse(e.target?.result as string));
      } catch {
        setError('Failed to parse JSON file.');
      }
    };
    reader.readAsText(file);
  };

  const handleLoadSample = async () => {
    try {
      const resp = await fetch('/sample-report.json');
      if (!resp.ok) {
        throw new Error(`HTTP ${resp.status}`);
      }
      loadJson(await resp.json());
    } catch {
      setError('Could not load sample-report.json.');
    }
  };

  const onDrop = useCallback((e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setIsDragging(false);
    if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
      handleFileUpload(e.dataTransfer.files[0]);
    }
  }, []);

  const onDragOver = useCallback((e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setIsDragging(true);
  }, []);

  const onDragLeave = useCallback((e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setIsDragging(false);
  }, []);

  if (report) {
    return <Dashboard report={report} onReset={() => setReport(null)} />;
  }

  return (
    <div className="min-h-screen bg-ink-950 flex flex-col items-center justify-center p-6 text-zinc-100">
      <div className="max-w-xl w-full text-center mb-10">
        <div className="inline-flex items-center gap-2 px-3 py-1 mb-5 text-xs font-mono text-ink-400 border border-ink-700 rounded-full bg-ink-900">
          kdoctor · Kotlin / Android / KMP / CMP
        </div>
        <h1 className="text-3xl font-semibold tracking-tight text-white mb-3">
          Code Health Dashboard
        </h1>
        <p className="text-ink-400 text-sm leading-relaxed">
          Drop the JSON output from{' '}
          <code className="bg-ink-800 px-1.5 py-0.5 rounded font-mono text-zinc-200">kdoctor scan --json</code>{' '}
          to inspect your Health Score, clusters, and prioritized findings.
        </p>
      </div>

      <div
        onDrop={onDrop}
        onDragOver={onDragOver}
        onDragLeave={onDragLeave}
        className={`w-full max-w-lg p-10 border border-dashed rounded-xl transition-colors flex flex-col items-center justify-center cursor-pointer ${
          isDragging
            ? 'border-accent-emerald bg-accent-emerald/5'
            : 'border-ink-700 bg-ink-900 hover:border-ink-600'
        }`}
        onClick={() => document.getElementById('file-upload')?.click()}
      >
        <UploadCloud className={`w-10 h-10 mb-4 ${isDragging ? 'text-accent-emerald' : 'text-ink-500'}`} />
        <h2 className="text-base font-medium text-white mb-1">Drop report JSON here</h2>
        <p className="text-ink-500 text-xs mb-6">or select a local file</p>

        <input
          id="file-upload"
          type="file"
          accept=".json,application/json"
          className="hidden"
          onChange={(e) => {
            if (e.target.files && e.target.files.length > 0) {
              handleFileUpload(e.target.files[0]);
            }
          }}
        />

        <div className="flex flex-wrap items-center justify-center gap-3">
          <button
            type="button"
            className="flex items-center gap-2 bg-white hover:bg-zinc-200 text-ink-950 px-4 py-2 rounded-lg text-sm font-medium transition-colors"
          >
            <FileJson className="w-4 h-4" />
            Select JSON
          </button>
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              void handleLoadSample();
            }}
            className="flex items-center gap-2 bg-ink-800 hover:bg-ink-700 text-zinc-200 px-4 py-2 rounded-lg text-sm font-medium border border-ink-700 transition-colors"
          >
            <Sparkles className="w-4 h-4" />
            Load Sample Report
          </button>
        </div>
      </div>

      {error && (
        <div className="mt-5 max-w-lg w-full p-3 bg-accent-rose/10 border border-accent-rose/30 rounded-lg text-accent-rose text-sm">
          {error}
        </div>
      )}
    </div>
  );
}

export default App;
