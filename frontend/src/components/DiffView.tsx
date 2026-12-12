import React from 'react';
import { Columns, List } from 'lucide-react';

interface DiffLine {
  type: 'added' | 'removed' | 'unchanged';
  value: string;
  oldLineNumber?: number;
  newLineNumber?: number;
}

interface DiffViewProps {
  oldContent: string;
  newContent: string;
  oldTitle: string;
  newTitle: string;
  layoutMode: 'split' | 'unified';
  onLayoutChange: (mode: 'split' | 'unified') => void;
}

export const DiffView: React.FC<DiffViewProps> = ({
  oldContent,
  newContent,
  oldTitle,
  newTitle,
  layoutMode,
  onLayoutChange,
}) => {
  // Simple, highly robust line-by-line diff algorithm
  const getDiffLines = (): DiffLine[] => {
    const oldLines = oldContent.split('\n');
    const newLines = newContent.split('\n');
    const result: DiffLine[] = [];

    let i = 0, j = 0;
    while (i < oldLines.length || j < newLines.length) {
      if (i < oldLines.length && j < newLines.length && oldLines[i] === newLines[j]) {
        result.push({
          type: 'unchanged',
          value: oldLines[i],
          oldLineNumber: i + 1,
          newLineNumber: j + 1,
        });
        i++;
        j++;
      } else if (j < newLines.length && (i >= oldLines.length || !oldLines.slice(i).includes(newLines[j]))) {
        result.push({
          type: 'added',
          value: newLines[j],
          newLineNumber: j + 1,
        });
        j++;
      } else {
        result.push({
          type: 'removed',
          value: oldLines[i],
          oldLineNumber: i + 1,
        });
        i++;
      }
    }
    return result;
  };

  const diffLines = getDiffLines();

  return (
    <div className="flex-1 flex flex-col h-full bg-themeBgSecondary rounded-2xl border border-themeBorder shadow-lg overflow-hidden animate-fade-in">
      
      {/* Diff View Header Controls */}
      <div className="p-4 border-b border-themeBorder bg-themeBgPrimary/60 backdrop-blur-md flex items-center justify-between gap-4 select-none">
        <div className="space-y-1">
          <h3 className="text-xs font-bold text-themeTextPrimary uppercase tracking-wider">Comparison Diffs</h3>
          <p className="text-[10px] text-themeTextMuted font-mono">
            Comparing: {oldTitle} ➔ {newTitle}
          </p>
        </div>

        {/* Layout Selector Controls */}
        <div className="flex items-center gap-1 rounded-xl bg-themeBgPrimary border border-themeBorder/60 p-1">
          <button
            type="button"
            onClick={() => onLayoutChange('split')}
            className={`py-1.5 px-3 rounded-lg flex items-center gap-1.5 text-[10px] font-bold transition-all cursor-pointer ${
              layoutMode === 'split'
                ? 'bg-themeBgSecondary text-themeTextPrimary shadow-xs scale-102'
                : 'text-themeTextMuted hover:text-themeTextPrimary'
            }`}
          >
            <Columns size={12} />
            <span>Split Pane</span>
          </button>
          <button
            type="button"
            onClick={() => onLayoutChange('unified')}
            className={`py-1.5 px-3 rounded-lg flex items-center gap-1.5 text-[10px] font-bold transition-all cursor-pointer ${
              layoutMode === 'unified'
                ? 'bg-themeBgSecondary text-themeTextPrimary shadow-xs scale-102'
                : 'text-themeTextMuted hover:text-themeTextPrimary'
            }`}
          >
            <List size={12} />
            <span>Unified Inline</span>
          </button>
        </div>
      </div>

      {/* Render Engine Content */}
      <div className="flex-1 overflow-auto bg-themeBgPrimary/40 p-4 min-h-[300px]">
        {layoutMode === 'unified' ? (
          /* ================= UNIFIED INLINE LAYOUT ================= */
          <div className="font-mono text-xs leading-relaxed border border-themeBorder rounded-xl overflow-hidden divide-y divide-themeBorder/40 bg-themeBgSecondary shadow-xs">
            {diffLines.map((line, index) => {
              const isAdded = line.type === 'added';
              const isRemoved = line.type === 'removed';
              return (
                <div
                  key={index}
                  className={`grid grid-cols-[45px_45px_1fr] group ${
                    isAdded
                      ? 'bg-emerald-500/10 text-emerald-800 dark:text-emerald-300 border-l-4 border-emerald-500'
                      : isRemoved
                      ? 'bg-rose-500/10 text-rose-800 dark:text-rose-300 border-l-4 border-rose-500'
                      : 'text-themeTextSecondary border-l-4 border-transparent hover:bg-themeBgPrimary/60'
                  }`}
                >
                  {/* Line Numbers */}
                  <span className="text-[9px] font-semibold text-themeTextMuted select-none text-right pr-3 py-1 border-r border-themeBorder/60">
                    {line.oldLineNumber || ''}
                  </span>
                  <span className="text-[9px] font-semibold text-themeTextMuted select-none text-right pr-3 py-1 border-r border-themeBorder/60">
                    {line.newLineNumber || ''}
                  </span>
                  {/* Content line */}
                  <span className="pl-4 py-1 whitespace-pre-wrap select-text break-all">
                    <span className="font-bold select-none mr-2">
                      {isAdded ? '+' : isRemoved ? '-' : ' '}
                    </span>
                    {line.value}
                  </span>
                </div>
              );
            })}
          </div>
        ) : (
          /* ================= SPLIT PANE LAYOUT ================= */
          <div className="grid grid-cols-2 divide-x divide-themeBorder border border-themeBorder rounded-xl overflow-hidden bg-themeBgSecondary shadow-xs">
            
            {/* Left Pane (Old / Deletions) */}
            <div className="flex flex-col font-mono text-xs leading-relaxed overflow-x-auto divide-y divide-themeBorder/40">
              <div className="p-3 bg-themeBgPrimary/60 border-b border-themeBorder text-[10px] uppercase font-bold tracking-wider text-themeTextMuted">
                {oldTitle}
              </div>
              {diffLines
                .filter((l) => l.type !== 'added')
                .map((line, idx) => (
                  <div
                    key={idx}
                    className={`grid grid-cols-[40px_1fr] py-1 ${
                      line.type === 'removed'
                        ? 'bg-rose-500/10 text-rose-800 dark:text-rose-300 font-semibold border-l-4 border-rose-500'
                        : 'text-themeTextSecondary hover:bg-themeBgPrimary/60 border-l-4 border-transparent'
                    }`}
                  >
                    <span className="text-[9px] text-right text-themeTextMuted select-none pr-3 border-r border-themeBorder/60">
                      {line.oldLineNumber}
                    </span>
                    <span className="pl-4 whitespace-pre-wrap select-text break-all">
                      <span className="font-bold select-none mr-2">
                        {line.type === 'removed' ? '-' : ' '}
                      </span>
                      {line.value}
                    </span>
                  </div>
                ))}
            </div>

            {/* Right Pane (New / Additions) */}
            <div className="flex flex-col font-mono text-xs leading-relaxed overflow-x-auto divide-y divide-themeBorder/40">
              <div className="p-3 bg-themeBgPrimary/60 border-b border-themeBorder text-[10px] uppercase font-bold tracking-wider text-themeTextMuted">
                {newTitle}
              </div>
              {diffLines
                .filter((l) => l.type !== 'removed')
                .map((line, idx) => (
                  <div
                    key={idx}
                    className={`grid grid-cols-[40px_1fr] py-1 ${
                      line.type === 'added'
                        ? 'bg-emerald-500/10 text-emerald-800 dark:text-emerald-300 font-semibold border-l-4 border-emerald-500'
                        : 'text-themeTextSecondary hover:bg-themeBgPrimary/60 border-l-4 border-transparent'
                    }`}
                  >
                    <span className="text-[9px] text-right text-themeTextMuted select-none pr-3 border-r border-themeBorder/60">
                      {line.newLineNumber}
                    </span>
                    <span className="pl-4 whitespace-pre-wrap select-text break-all">
                      <span className="font-bold select-none mr-2">
                        {line.type === 'added' ? '+' : ' '}
                      </span>
                      {line.value}
                    </span>
                  </div>
                ))}
            </div>

          </div>
        )}
      </div>
    </div>
  );
};
