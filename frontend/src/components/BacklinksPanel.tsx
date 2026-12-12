import { useEffect, useState } from 'react';
import type { Article } from '../types';
import { Link2 } from 'lucide-react';

interface BacklinksPanelProps {
  slug: string;
  onNavigate: (slug: string) => void;
}

// BacklinksPanel fetches and renders the list of articles linking to the current page.
// Hidden entirely when the article has no inbound WikiLinks.
export function BacklinksPanel({ slug, onNavigate }: BacklinksPanelProps) {
  // The fetched links are stored together with the slug they belong to, so results arriving for a
  // previous article are simply not rendered. Clearing state synchronously at the top of the
  // effect did the same job but forced an extra render pass on every navigation.
  const [fetched, setFetched] = useState<{ slug: string; links: Article[] }>({ slug, links: [] });

  useEffect(() => {
    let cancelled = false;
    fetch(`/api/articles/${slug}/backlinks`)
      .then((res) => (res.ok ? res.json() : []))
      .then((data: Article[]) => {
        if (!cancelled) setFetched({ slug, links: Array.isArray(data) ? data : [] });
      })
      .catch(() => {
        if (!cancelled) setFetched({ slug, links: [] });
      });
    return () => {
      cancelled = true;
    };
  }, [slug]);

  const backlinks = fetched.slug === slug ? fetched.links : [];

  if (backlinks.length === 0) return null;

  return (
    <div className="mt-10 pt-5 border-t border-themeBorder/60 no-print select-none">
      <h4 className="flex items-center gap-1.5 text-[10px] font-bold uppercase tracking-widest text-themeTextMuted mb-3">
        <Link2 size={11} />
        Linked from
      </h4>
      <div className="flex flex-wrap gap-2">
        {backlinks.map((bl) => (
          <button
            key={bl.slug}
            onClick={() => onNavigate(bl.slug)}
            title={bl.description || bl.title}
            className="text-xs px-2.5 py-1 rounded-full border border-themeBorder bg-themeBgSecondary text-themeAccent hover:bg-themeAccentBg hover:text-themeAccentHover hover:border-themeAccent/40 font-medium transition-colors cursor-pointer"
          >
            {bl.title}
          </button>
        ))}
      </div>
    </div>
  );
}
