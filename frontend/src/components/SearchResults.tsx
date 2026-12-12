import React, { useState, useEffect } from 'react';
import { Search, ArrowLeft, Clock, AlertCircle } from 'lucide-react';
import { formatRelativeTime } from '../utils';
import { ThemeOrnament } from './ThemeOrnament';

interface SearchResult {
  title: string;
  slug: string;
  score: number;
  timestamp: string;
  snippets: string[];
}

interface SearchResultsProps {
  initialQuery: string;
  onNavigate: (slug: string) => void;
  wikiName: string;
  activeTheme: string;
  darkMode: boolean;
}

export const SearchResults: React.FC<SearchResultsProps> = ({
  initialQuery,
  onNavigate,
  wikiName,
  activeTheme,
  darkMode,
}) => {
  const [query, setQuery] = useState(initialQuery);
  const [activeSearch, setActiveSearch] = useState(initialQuery);
  const [prevInitialQuery, setPrevInitialQuery] = useState(initialQuery);
  const [results, setResults] = useState<SearchResult[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [timeTakenMs, setTimeTakenMs] = useState(0);

  // Sync state if URL query changes during rendering (avoids cascading render effect)
  if (initialQuery !== prevInitialQuery) {
    setPrevInitialQuery(initialQuery);
    setQuery(initialQuery);
    setActiveSearch(initialQuery);
    setIsLoading(true);
  }

  // Execute full-text search against Go API
  useEffect(() => {
    const runSearch = async () => {
      if (!activeSearch.trim()) {
        setResults([]);
        setIsLoading(false);
        return;
      }

      setIsLoading(true);
      const startTime = performance.now();

      try {
        const response = await fetch(`/api/search?q=${encodeURIComponent(activeSearch.trim())}`);
        if (!response.ok) {
          console.error('FTS Search error: Search request failed');
          setResults([]);
        } else {
          const data = await response.json();
          setResults(data || []);
        }
      } catch (err) {
        console.error('FTS Search error:', err);
        setResults([]);
      } finally {
        const endTime = performance.now();
        setTimeTakenMs(Math.round(endTime - startTime));
        setIsLoading(false);
      }
    };

    void runSearch();
  }, [activeSearch]);

  const handleSubmit = (e: React.SyntheticEvent) => {
    e.preventDefault();
    if (query.trim()) {
      setActiveSearch(query.trim());
      // Update window history without triggering popstate reload
      const cleanUrl = `/search?q=${encodeURIComponent(query.trim())}`;
      window.history.pushState(null, '', cleanUrl);
    }
  };

  return (
    <div className="flex-1 h-screen flex flex-col bg-themeBgPrimary min-w-0">
      
      {/* Search Bar Top Header Panel */}
      <div className="p-4 border-b border-themeBorder bg-themeBgSecondary/80 backdrop-blur-md flex items-center gap-4 select-none">
        <button
          onClick={() => onNavigate('home')}
          className="p-2 rounded-xl border border-themeBorder bg-themeBgSecondary text-themeTextMuted hover:text-themeTextPrimary hover:bg-themeBgPrimary active:scale-95 transition-all cursor-pointer"
          title="Return to Dashboard"
        >
          <ArrowLeft size={16} />
        </button>

        <form onSubmit={handleSubmit} className="flex-1 max-w-2xl">
          <div className="relative group">
            <Search size={16} className="absolute left-4 top-1/2 -translate-y-1/2 text-themeTextMuted group-focus-within:text-themeAccent transition-colors" />
            <input
              type="text"
              placeholder={`Search ${wikiName}...`}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              className="w-full pl-11 pr-4 py-2 rounded-xl bg-themeBgPrimary border border-themeBorder focus:outline-hidden focus:ring-2 focus:ring-themeAccent text-sm text-themeTextPrimary transition-all placeholder:text-themeTextMuted"
            />
          </div>
        </form>
      </div>

      {/* Results Main Scroll Panel */}
      <div className="flex-1 overflow-y-auto p-6 sm:p-10">
        <div className="max-w-2xl lg:max-w-3xl 2xl:max-w-5xl mx-auto space-y-6">
          
          {/* Search Metrics Bar */}
          {!isLoading && (
            <div className="text-xs text-themeTextMuted font-semibold select-none">
              About {results.length} result{results.length === 1 ? '' : 's'} ({timeTakenMs}ms)
            </div>
          )}

          {isLoading ? (
            // Search loading skeleton items
            <div className="space-y-6 animate-pulse select-none">
              {[1, 2, 3].map((i) => (
                <div key={i} className="space-y-2">
                  <div className="h-4 bg-themeBorder/70 rounded-md w-2/3"></div>
                  <div className="h-3 bg-themeBorder/70 rounded-md w-1/3"></div>
                  <div className="h-3 bg-themeBorder/70 rounded-md w-full"></div>
                </div>
              ))}
            </div>
          ) : results.length === 0 ? (
            // No matches found display & tip sheet
            <div className="p-8 border border-dashed border-themeBorder rounded-2xl bg-themeBgSecondary text-center space-y-4">
              <AlertCircle size={32} className="mx-auto text-themeTextMuted" />
              <h3 className="text-base font-bold text-themeTextPrimary">
                No results found for "{activeSearch}"
              </h3>
              
              <div className="text-xs text-themeTextMuted max-w-sm mx-auto text-left space-y-2">
                <p className="font-semibold text-center mb-2">Search tips to try:</p>
                <ul className="list-disc pl-4 space-y-1">
                  <li>Double check spelling and keywords.</li>
                  <li>Use **wildcards** like `go*` to match "go", "golang", "gopher".</li>
                  <li>Wrap terms in **quotes** `"personal wiki"` to search exact phrases.</li>
                  <li>Join terms with capital **AND / OR** logic like `react OR vue`.</li>
                </ul>
              </div>
            </div>
          ) : (
            // Google-style list of search results
            <div className="space-y-6 pb-12">
              {results.map((hit) => (
                <div
                  key={hit.slug}
                  className="group space-y-1.5 p-4 rounded-xl border border-transparent hover:bg-themeBgSecondary hover:border-themeBorder transition-all duration-150 cursor-pointer"
                  onClick={() => onNavigate(hit.slug)}
                >
                  {/* Result Title link */}
                  <h3 className="text-lg font-bold text-themeAccent group-hover:text-themeAccentHover group-hover:underline underline-offset-4 decoration-2 decoration-themeAccent/50 transition-colors">
                    {hit.title}
                  </h3>

                  {/* Canonical URL line — derived from the live origin so it stays correct
                      behind a custom port, a Docker port remap, or a reverse-proxied domain */}
                  <div className="font-mono text-[10px] text-themeAccentSecondary truncate select-all">
                    {window.location.origin}/articles/{hit.slug}
                  </div>

                  {/* Matching snippets containing highlighted mark tags */}
                  <div className="space-y-1.5 pt-1">
                    {hit.snippets.map((snippet, idx) => (
                      <p
                        key={idx}
                        className="text-xs leading-relaxed text-themeTextSecondary selection:bg-themeAccentBg"
                        dangerouslySetInnerHTML={{
                          __html: `... ${snippet} ...`
                        }}
                      />
                    ))}
                  </div>

                  {/* Relative update stamp */}
                  <div className="flex items-center gap-1 text-[9px] font-bold text-themeTextMuted pt-1 select-none">
                    <Clock size={10} />
                    <span>Edited {formatRelativeTime(hit.timestamp)}</span>
                  </div>
                </div>
              ))}
            </div>
          )}

          <ThemeOrnament themeName={activeTheme} darkMode={darkMode} className="mt-10 mb-2" />

        </div>
      </div>
    </div>
  );
};
