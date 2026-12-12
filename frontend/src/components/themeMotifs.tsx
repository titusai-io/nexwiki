import type { ReactElement } from 'react';

interface MotifPalette {
  primary: string;
  secondary: string;
  accent: string;
  highlight: string;
  ink: string;
}

interface MotifDefinition {
  light: MotifPalette;
  dark: MotifPalette;
  render: (p: MotifPalette) => ReactElement;
}

function starPoints(cx: number, cy: number, outerR: number, innerR: number, points = 5): string {
  const coords: string[] = [];
  const step = Math.PI / points;
  for (let i = 0; i < points * 2; i += 1) {
    const r = i % 2 === 0 ? outerR : innerR;
    const angle = -Math.PI / 2 + i * step;
    const x = cx + r * Math.cos(angle);
    const y = cy + r * Math.sin(angle);
    coords.push(`${x.toFixed(2)},${y.toFixed(2)}`);
  }
  return coords.join(' ');
}

function renderLaurelArc(
  side: 'left' | 'right',
  fill: string,
  stroke: string,
  spread = 1,
): ReactElement {
  const transform =
    side === 'left'
      ? `translate(60 24) scale(${spread} 1) translate(-60 -24)`
      : `translate(60 24) scale(${-spread} 1) translate(-60 -24)`;

  return (
    <g transform={transform}>
      <path
        d="M55 39 C42 38 32 32 25 22 C23 19 22 16 22 13"
        fill="none"
        stroke={stroke}
        strokeWidth="1.15"
      />
      <path
        d="M46 37 C43 33 41 33 39 36 C42 38 45 38 46 37 Z"
        fill={fill}
        fillOpacity="0.82"
        stroke={stroke}
        strokeWidth="0.75"
      />
      <path
        d="M41 35 C37 37 35 39 38 41 C41 40 42 37 41 35 Z"
        fill={fill}
        fillOpacity="0.72"
        stroke={stroke}
        strokeWidth="0.75"
      />
      <path
        d="M36 32 C34 27 32 27 30 30 C32 33 35 33 36 32 Z"
        fill={fill}
        fillOpacity="0.85"
        stroke={stroke}
        strokeWidth="0.75"
      />
      <path
        d="M32 30 C27 31 25 33 28 35 C31 35 32 32 32 30 Z"
        fill={fill}
        fillOpacity="0.74"
        stroke={stroke}
        strokeWidth="0.75"
      />
      <path
        d="M28 26 C27 21 25 20 23 23 C24 26 27 27 28 26 Z"
        fill={fill}
        fillOpacity="0.85"
        stroke={stroke}
        strokeWidth="0.75"
      />
      <path
        d="M25 23 C20 23 18 25 21 28 C24 27 25 25 25 23 Z"
        fill={fill}
        fillOpacity="0.74"
        stroke={stroke}
        strokeWidth="0.75"
      />
      <path
        d="M23 18 C24 14 22 12 20 14 C20 17 22 18 23 18 Z"
        fill={fill}
        fillOpacity="0.85"
        stroke={stroke}
        strokeWidth="0.75"
      />
    </g>
  );
}

const THEME_MOTIFS: Record<string, MotifDefinition> = {
  'mlk-day': {
    light: {
      primary: '#dce4ee',
      secondary: '#4d6b53',
      accent: '#b08a44',
      highlight: '#f1f5fa',
      ink: '#334a66',
    },
    dark: {
      primary: '#c9d7e8',
      secondary: '#7ca683',
      accent: '#d6b46c',
      highlight: '#e6eef7',
      ink: '#8ba8c9',
    },
    render: (p) => (
      <g>
        {/* Soft horizontal olive sprig beneath the dove */}
        <path
          d="M28 36 C44 41 76 41 92 36"
          fill="none"
          stroke={p.secondary}
          strokeWidth="1.1"
          strokeOpacity="0.75"
        />
        <path
          d="M36 37 C33 34 30 34 29 36 C32 38 35 38 36 37 Z"
          fill={p.secondary}
          fillOpacity="0.65"
        />
        <path
          d="M84 37 C87 34 90 34 91 36 C88 38 85 38 84 37 Z"
          fill={p.secondary}
          fillOpacity="0.65"
        />

        {/* Back swept wing */}
        <path
          d="M54 22 C47 12 39 7 31 8 C35 13 38 17 44 21 C47 23 51 24 54 22 Z"
          fill={p.highlight}
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path d="M36 10 C41 14 45 17 50 20" fill="none" stroke={p.ink} strokeWidth="0.7" strokeOpacity="0.55" />

        {/* Tail feathers */}
        <path
          d="M44 26 L31 30 L34 25 L29 24 L42 23 Z"
          fill={p.primary}
          stroke={p.ink}
          strokeWidth="1.05"
        />

        {/* Dove body and head */}
        <path
          d="M42 25 C46 21 53 20 60 20 C65 18 68 15 72 15 C75 15 77 17 77 19 C77 21 75 23 72 24 C69 27 64 31 56 32 C49 32 45 29 42 25 Z"
          fill={p.primary}
          stroke={p.ink}
          strokeWidth="1.15"
        />

        {/* Front uplifted wing */}
        <path
          d="M56 23 C52 14 48 8 42 5 C45 10 46 14 49 18 C46 15 43 13 40 12 C44 17 47 21 53 25 C55 26 57 25 56 23 Z"
          fill={p.highlight}
          stroke={p.ink}
          strokeWidth="1.1"
        />
        <path d="M46 10 C49 14 51 18 54 22" fill="none" stroke={p.ink} strokeWidth="0.75" strokeOpacity="0.55" />

        {/* Eye and beak */}
        <circle cx="73.2" cy="18.2" r="0.85" fill={p.ink} />
        <path d="M77 18.6 L81.2 19.6 L77 20.5 Z" fill={p.accent} stroke={p.ink} strokeWidth="0.7" />

        {/* Olive sprig held in beak */}
        <path
          d="M80 19.8 C85 21 89 24 94 28"
          fill="none"
          stroke={p.secondary}
          strokeWidth="1.15"
        />
        <path
          d="M84 21.5 C86 18 89 17.5 90 19.5 C88 21.5 85.5 22 84 21.5 Z"
          fill={p.secondary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="0.6"
        />
        <path
          d="M87.5 24 C86 27 87.5 29.5 89.5 28.5 C90 26.5 89 24.5 87.5 24 Z"
          fill={p.secondary}
          fillOpacity="0.85"
          stroke={p.ink}
          strokeWidth="0.6"
        />
        <path
          d="M90.5 25.5 C93.5 23.5 96 24.5 95.5 26.5 C93.5 27.5 91.5 27 90.5 25.5 Z"
          fill={p.secondary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="0.6"
        />
        <circle cx="85.8" cy="24.2" r="1.15" fill={p.accent} stroke={p.ink} strokeWidth="0.55" />
      </g>
    ),
  },

  'valentine-day': {
    light: {
      primary: '#b24354',
      secondary: '#4d6c55',
      accent: '#d48f9a',
      highlight: '#f2d8dd',
      ink: '#6e2c39',
    },
    dark: {
      primary: '#d97888',
      secondary: '#7ca687',
      accent: '#e8aeb8',
      highlight: '#f5dbe0',
      ink: '#c47b89',
    },
    render: (p) => (
      <g>
        {/* Symmetrical botanical scrolling tendrils and rose leaves */}
        {(['left', 'right'] as const).map((side) => (
          <g
            key={side}
            transform={side === 'right' ? 'translate(120 0) scale(-1 1)' : undefined}
          >
            <path
              d="M46 28 C38 31 30 30 23 25 C19 22 17 18 20 15 C22 13 25 14 25 17"
              fill="none"
              stroke={p.secondary}
              strokeWidth="1.15"
            />
            <path
              d="M44 31 C36 36 28 38 20 35"
              fill="none"
              stroke={p.secondary}
              strokeWidth="0.95"
              strokeOpacity="0.8"
            />
            <path
              d="M36 29 C33 24 29 22 27 25 C29 28 33 30 36 29 Z"
              fill={p.secondary}
              fillOpacity="0.8"
              stroke={p.ink}
              strokeWidth="0.65"
            />
            <path
              d="M32 33 C29 36 25 36 24 33 C27 31 30 31 32 33 Z"
              fill={p.secondary}
              fillOpacity="0.75"
              stroke={p.ink}
              strokeWidth="0.65"
            />
            <path
              d="M27 24 C25 19 21 18 20 21 C22 23 25 25 27 24 Z"
              fill={p.secondary}
              fillOpacity="0.72"
              stroke={p.ink}
              strokeWidth="0.6"
            />
            <circle cx="17.5" cy="25" r="1.7" fill={p.accent} stroke={p.ink} strokeWidth="0.7" />
          </g>
        ))}

        {/* Classic layered heart */}
        <path
          d="M60 39 C58 37.2 44 28.5 44 19.2 C44 13.8 48.2 10 53 10 C56.4 10 58.9 11.9 60 14.4 C61.1 11.9 63.6 10 67 10 C71.8 10 76 13.8 76 19.2 C76 28.5 62 37.2 60 39 Z"
          fill={p.primary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="1.25"
        />
        {/* Inner delicate engraved heart contour */}
        <path
          d="M60 34.4 C58.6 33.1 48.2 26.5 48.2 19.8 C48.2 16.2 50.9 13.7 53.9 13.7 C56.4 13.7 58.6 15.2 60 17.3 C61.4 15.2 63.6 13.7 66.1 13.7 C69.1 13.7 71.8 16.2 71.8 19.8 C71.8 26.5 61.4 33.1 60 34.4 Z"
          fill="none"
          stroke={p.highlight}
          strokeWidth="0.95"
          strokeOpacity="0.85"
        />
        <circle cx="60" cy="42" r="1.2" fill={p.accent} />
      </g>
    ),
  },

  'black-history-month': {
    light: {
      primary: '#a63a35',
      secondary: '#326348',
      accent: '#b88934',
      highlight: '#ead8ad',
      ink: '#3d3228',
    },
    dark: {
      primary: '#d66d66',
      secondary: '#62a17d',
      accent: '#dbb35e',
      highlight: '#ebd7a4',
      ink: '#baa791',
    },
    render: (p) => (
      <g>
        {renderLaurelArc('left', p.secondary, p.ink, 1.05)}
        {renderLaurelArc('right', p.secondary, p.ink, 1.05)}

        {/* Outer woven medallion ring */}
        <circle cx="60" cy="24" r="15.5" fill={p.highlight} fillOpacity="0.35" stroke={p.ink} strokeWidth="1.2" />
        <circle cx="60" cy="24" r="12.8" fill="none" stroke={p.accent} strokeWidth="1.2" />

        {/* Woven geometric heritage diamond & chevron lattice */}
        <polygon points="60,11.8 72.2,24 60,36.2 47.8,24" fill={p.accent} fillOpacity="0.28" stroke={p.ink} strokeWidth="1" />
        <polygon points="60,15.5 68.5,24 60,32.5 51.5,24" fill={p.primary} fillOpacity="0.82" stroke={p.ink} strokeWidth="0.9" />
        <polygon points="60,19 65,24 60,29 55,24" fill={p.secondary} fillOpacity="0.9" stroke={p.highlight} strokeWidth="0.8" />
        <polygon points="60,21.4 62.6,24 60,26.6 57.4,24" fill={p.accent} />

        {/* Cardinal geometric weave ticks */}
        <path d="M60 8.5 L60 11.2 M60 36.8 L60 39.5 M44.5 24 L47.2 24 M72.8 24 L75.5 24" stroke={p.ink} strokeWidth="1.05" />
        <circle cx="60" cy="40.5" r="1.4" fill={p.accent} stroke={p.ink} strokeWidth="0.6" />
      </g>
    ),
  },

  'presidents-day': {
    light: {
      primary: '#354f73',
      secondary: '#9c3d41',
      accent: '#b08a42',
      highlight: '#e6dfd0',
      ink: '#2b3d57',
    },
    dark: {
      primary: '#7a9bc4',
      secondary: '#cf7276',
      accent: '#d9b66a',
      highlight: '#cfc6b0',
      ink: '#9fb7d6',
    },
    render: (p) => (
      <g>
        {renderLaurelArc('left', p.accent, p.ink, 1.05)}
        {renderLaurelArc('right', p.accent, p.ink, 1.05)}

        {/* Three small heritage stars arcing above the column capital */}
        <polygon points={starPoints(49, 10.5, 2.5, 1.05)} fill={p.secondary} />
        <polygon points={starPoints(60, 8, 3.1, 1.3)} fill={p.accent} stroke={p.ink} strokeWidth="0.5" />
        <polygon points={starPoints(71, 10.5, 2.5, 1.05)} fill={p.secondary} />

        {/* Neoclassical Ionic abacus & volute scrolls */}
        <rect x="45.5" y="14.5" width="29" height="3.2" rx="0.8" fill={p.highlight} stroke={p.ink} strokeWidth="1.1" />
        <circle cx="48" cy="20.2" r="3.4" fill={p.highlight} stroke={p.ink} strokeWidth="1.1" />
        <path d="M48 18.7 A1.5 1.5 0 1 1 46.8 20.6" fill="none" stroke={p.ink} strokeWidth="0.9" />
        <circle cx="72" cy="20.2" r="3.4" fill={p.highlight} stroke={p.ink} strokeWidth="1.1" />
        <path d="M72 18.7 A1.5 1.5 0 1 0 73.2 20.6" fill="none" stroke={p.ink} strokeWidth="0.9" />

        {/* Fluted column shaft */}
        <rect x="51.5" y="17.7" width="17" height="19.8" fill={p.primary} fillOpacity="0.22" stroke={p.ink} strokeWidth="1.1" />
        <line x1="55.2" y1="19" x2="55.2" y2="36.2" stroke={p.ink} strokeWidth="0.85" />
        <line x1="60" y1="19" x2="60" y2="36.2" stroke={p.ink} strokeWidth="0.85" />
        <line x1="64.8" y1="19" x2="64.8" y2="36.2" stroke={p.ink} strokeWidth="0.85" />

        {/* Classical plinth base */}
        <rect x="48.5" y="37.5" width="23" height="2.8" rx="0.7" fill={p.highlight} stroke={p.ink} strokeWidth="1.05" />
      </g>
    ),
  },

  'st-patricks-day': {
    light: {
      primary: '#2f6b4b',
      secondary: '#4b8763',
      accent: '#b58e3f',
      highlight: '#c7e2d0',
      ink: '#1f4a34',
    },
    dark: {
      primary: '#5fa37b',
      secondary: '#7ec297',
      accent: '#dbb86b',
      highlight: '#a7d9b9',
      ink: '#95caa9',
    },
    render: (p) => (
      <g>
        {/* Subtle flanking botanical tendrils */}
        <path d="M44 35 C36 37 29 35 23 31" fill="none" stroke={p.secondary} strokeWidth="1" strokeOpacity="0.75" />
        <path d="M76 35 C84 37 91 35 97 31" fill="none" stroke={p.secondary} strokeWidth="1" strokeOpacity="0.75" />
        <path d="M31 34 C29 31 26 30 25 32 C27 34 29 35 31 34 Z" fill={p.secondary} fillOpacity="0.7" />
        <path d="M89 34 C91 31 94 30 95 32 C93 34 91 35 89 34 Z" fill={p.secondary} fillOpacity="0.7" />

        {/* Graceful curving stem */}
        <path
          d="M60 24 C60 31 58.5 36 53.5 41.5"
          fill="none"
          stroke={p.ink}
          strokeWidth="1.7"
        />

        {/* Top shamrock leaflet */}
        <path
          d="M60 22 C54.5 18 52 12.5 55.2 9.2 C57.3 7.2 59.4 8.6 60 10.6 C60.6 8.6 62.7 7.2 64.8 9.2 C68 12.5 65.5 18 60 22 Z"
          fill={p.primary}
          fillOpacity="0.9"
          stroke={p.ink}
          strokeWidth="1.1"
        />
        {/* Left shamrock leaflet */}
        <path
          d="M58.5 23.2 C52 20 45.5 20.5 44.5 24.8 C43.8 27.6 46.2 28.8 48.2 28.4 C46.6 29.8 46.2 32.3 49 33.2 C53 34.5 56.8 29.5 58.5 23.2 Z"
          fill={p.secondary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="1.1"
        />
        {/* Right shamrock leaflet */}
        <path
          d="M61.5 23.2 C68 20 74.5 20.5 75.5 24.8 C76.2 27.6 73.8 28.8 71.8 28.4 C73.4 29.8 73.8 32.3 71 33.2 C67 34.5 63.2 29.5 61.5 23.2 Z"
          fill={p.secondary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="1.1"
        />

        {/* Delicate leaf midrib veins */}
        <path d="M60 20.5 L60 13 M57.2 24.2 L50 26.8 M62.8 24.2 L70 26.8" stroke={p.highlight} strokeWidth="0.8" />

        {/* Antique gold ribbon tie on stem */}
        <path
          d="M58.8 34.2 C54 31.5 51.5 34.2 54.8 36.2 L58.8 35.4 L63 36.2 C66.3 34.2 63.8 31.5 58.8 34.2 Z"
          fill={p.accent}
          stroke={p.ink}
          strokeWidth="0.85"
        />
        <path d="M58.2 35.6 L55.5 40.5 M59.6 35.6 L62.8 40.2" stroke={p.accent} strokeWidth="1.15" />
      </g>
    ),
  },

  easter: {
    light: {
      primary: '#f2ece1',
      secondary: '#4e7356',
      accent: '#c29b4a',
      highlight: '#d7c3dc',
      ink: '#47594c',
    },
    dark: {
      primary: '#e3dcd0',
      secondary: '#7ca884',
      accent: '#e0be6e',
      highlight: '#bda7c9',
      ink: '#a6baa9',
    },
    render: (p) => (
      <g>
        {/* Sweeping spring lily leaves left and right */}
        <path
          d="M57 36 C45 37 33 34 22 28 C32 29 44 30 56 33 Z"
          fill={p.secondary}
          fillOpacity="0.82"
          stroke={p.ink}
          strokeWidth="0.95"
        />
        <path
          d="M63 36 C75 37 87 34 98 28 C88 29 76 30 64 33 Z"
          fill={p.secondary}
          fillOpacity="0.82"
          stroke={p.ink}
          strokeWidth="0.95"
        />
        <path
          d="M58 37 C48 41 38 42 29 39 C39 38 48 36 57 35 Z"
          fill={p.secondary}
          fillOpacity="0.65"
          stroke={p.ink}
          strokeWidth="0.8"
        />
        <path
          d="M62 37 C72 41 82 42 91 39 C81 38 72 36 63 35 Z"
          fill={p.secondary}
          fillOpacity="0.65"
          stroke={p.ink}
          strokeWidth="0.8"
        />

        {/* Delicate unopened side buds */}
        <path d="M44 31 C40 26 37 22 36 18" fill="none" stroke={p.secondary} strokeWidth="1" />
        <path d="M36 18 C34 14 35 12 37.5 13.5 C39 15.5 38 17.5 36 18 Z" fill={p.primary} stroke={p.ink} strokeWidth="0.85" />
        <path d="M76 31 C80 26 83 22 84 18" fill="none" stroke={p.secondary} strokeWidth="1" />
        <path d="M84 18 C86 14 85 12 82.5 13.5 C81 15.5 82 17.5 84 18 Z" fill={p.primary} stroke={p.ink} strokeWidth="0.85" />

        {/* Back lily petals */}
        <path
          d="M60 34 C53 26 48 16 51 9 C55 11 58 17 60 23 C62 17 65 11 69 9 C72 16 67 26 60 34 Z"
          fill={p.highlight}
          fillOpacity="0.55"
          stroke={p.ink}
          strokeWidth="0.95"
        />
        {/* Central trumpet lily petals */}
        <path
          d="M60 35 C52 31 44 25 43 17 C49 16 55 20 60 26 C65 20 71 16 77 17 C76 25 68 31 60 35 Z"
          fill={p.primary}
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path
          d="M60 35 C55 28 54 16 60 7 C66 16 65 28 60 35 Z"
          fill={p.primary}
          stroke={p.ink}
          strokeWidth="1.1"
        />

        {/* Golden lily stamens */}
        <path d="M60 28 C58 23 57 19 56.5 16.5 M60 28 L60 15 M60 28 C62 23 63 19 63.5 16.5" stroke={p.accent} strokeWidth="0.95" />
        <ellipse cx="56.4" cy="15.8" rx="1.2" ry="0.8" fill={p.accent} />
        <ellipse cx="60" cy="14.3" rx="1.25" ry="0.85" fill={p.accent} />
        <ellipse cx="63.6" cy="15.8" rx="1.2" ry="0.8" fill={p.accent} />
      </g>
    ),
  },

  'earth-day': {
    light: {
      primary: '#3c6e85',
      secondary: '#466e4e',
      accent: '#b38d4c',
      highlight: '#cde0e8',
      ink: '#2c4f61',
    },
    dark: {
      primary: '#6fa3ba',
      secondary: '#76a87f',
      accent: '#d9b875',
      highlight: '#9bc4d6',
      ink: '#94bdd1',
    },
    render: (p) => (
      <g>
        {/* Symmetrical botanical oak leaves flanking the globe */}
        {(['left', 'right'] as const).map((side) => (
          <g
            key={side}
            transform={side === 'right' ? 'translate(120 0) scale(-1 1)' : undefined}
          >
            <path
              d="M46 34 C38 35 30 33 24 27 C27 25 27 22 25 20 C29 20 32 18 33 15 C36 18 39 19 41 18 C40 23 42 28 46 34 Z"
              fill={p.secondary}
              fillOpacity="0.82"
              stroke={p.ink}
              strokeWidth="0.95"
            />
            <path d="M44 33 C37 30 31 26 27 22" fill="none" stroke={p.highlight} strokeWidth="0.7" strokeOpacity="0.75" />
          </g>
        ))}

        {/* Fine brass meridian cradle arc */}
        <path d="M43 26 A17 17 0 0 0 77 26" fill="none" stroke={p.accent} strokeWidth="1.2" />

        {/* Classic meridian globe */}
        <circle cx="60" cy="23.5" r="13.5" fill={p.highlight} fillOpacity="0.45" stroke={p.ink} strokeWidth="1.2" />

        {/* Stylized landmass contours */}
        <path
          d="M52 16 C55 15 58 17 57 20 C55 22 57 25 54 28 C51 27 49 23 50 19 Z"
          fill={p.secondary}
          fillOpacity="0.55"
        />
        <path
          d="M63 14 C67 15 70 18 69 22 C66 24 68 27 65 30 C62 28 61 24 63 21 C61 18 61 16 63 14 Z"
          fill={p.secondary}
          fillOpacity="0.55"
        />

        {/* Meridians and parallels */}
        <ellipse cx="60" cy="23.5" rx="6.2" ry="13.5" fill="none" stroke={p.primary} strokeWidth="0.85" />
        <line x1="60" y1="10" x2="60" y2="37" stroke={p.primary} strokeWidth="0.85" />
        <line x1="46.5" y1="23.5" x2="73.5" y2="23.5" stroke={p.primary} strokeWidth="0.85" />
        <path d="M48.5 17.5 Q60 20 71.5 17.5" fill="none" stroke={p.primary} strokeWidth="0.75" />
        <path d="M48.5 29.5 Q60 27 71.5 29.5" fill="none" stroke={p.primary} strokeWidth="0.75" />

        {/* Small pedestal finial */}
        <circle cx="60" cy="41.5" r="1.35" fill={p.accent} />
      </g>
    ),
  },

  'mothers-day': {
    light: {
      primary: '#b85268',
      secondary: '#4c6e58',
      accent: '#d99aa8',
      highlight: '#f2dae0',
      ink: '#6e3242',
    },
    dark: {
      primary: '#de8296',
      secondary: '#7aa88a',
      accent: '#e8b5c0',
      highlight: '#f5dbe1',
      ink: '#c78594',
    },
    render: (p) => (
      <g>
        {/* Arching slender carnation leaves */}
        <path
          d="M58 36 C47 36 35 33 24 27 C34 29 45 31 57 34 Z"
          fill={p.secondary}
          fillOpacity="0.82"
          stroke={p.ink}
          strokeWidth="0.85"
        />
        <path
          d="M62 36 C73 36 85 33 96 27 C86 29 75 31 63 34 Z"
          fill={p.secondary}
          fillOpacity="0.82"
          stroke={p.ink}
          strokeWidth="0.85"
        />
        <path
          d="M58 38 C49 41 40 41 32 39"
          fill="none"
          stroke={p.secondary}
          strokeWidth="1.2"
        />
        <path
          d="M62 38 C71 41 80 41 88 39"
          fill="none"
          stroke={p.secondary}
          strokeWidth="1.2"
        />

        {/* Stem and cupped calyx */}
        <path d="M60 32 L60 42" stroke={p.secondary} strokeWidth="1.6" />
        <path
          d="M55.5 29 C56.5 34 58.2 36 60 36 C61.8 36 63.5 34 64.5 29 L62 30.5 L60 29 L58 30.5 Z"
          fill={p.secondary}
          stroke={p.ink}
          strokeWidth="0.9"
        />

        {/* Outer ruffled carnation petal tier */}
        <path
          d="M45 22 C43 18 45.5 14 49 15 C49.5 11.5 53.5 9.5 56.5 11.5 C58.5 8.5 61.5 8.5 63.5 11.5 C66.5 9.5 70.5 11.5 71 15 C74.5 14 77 18 75 22 C76 26 72.5 29.5 68 29 C65 31 55 31 52 29 C47.5 29.5 44 26 45 22 Z"
          fill={p.accent}
          fillOpacity="0.72"
          stroke={p.ink}
          strokeWidth="1.05"
        />
        {/* Middle ruffled petal tier */}
        <path
          d="M49.5 22.5 C48.5 19 51 16 54 16.8 C55 13.8 58 12.8 60 14.5 C62 12.8 65 13.8 66 16.8 C69 16 71.5 19 70.5 22.5 C70 26.2 65.5 28.2 60 28.2 C54.5 28.2 50 26.2 49.5 22.5 Z"
          fill={p.primary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="1"
        />
        {/* Inner crown petals */}
        <path
          d="M54 22.2 C54.5 18.8 57.5 17.5 60 19 C62.5 17.5 65.5 18.8 66 22.2 C64.5 25 55.5 25 54 22.2 Z"
          fill={p.highlight}
          fillOpacity="0.85"
          stroke={p.ink}
          strokeWidth="0.85"
        />
      </g>
    ),
  },

  'memorial-day': {
    light: {
      primary: '#a83434',
      secondary: '#4b6450',
      accent: '#2e2927',
      highlight: '#d67470',
      ink: '#5c2020',
    },
    dark: {
      primary: '#d66565',
      secondary: '#7c9c82',
      accent: '#2c2726',
      highlight: '#e6918e',
      ink: '#c47474',
    },
    render: (p) => (
      <g>
        {renderLaurelArc('left', p.secondary, p.ink, 1.05)}
        {renderLaurelArc('right', p.secondary, p.ink, 1.05)}

        {/* Four overlapping Flanders poppy petals */}
        <path
          d="M60 23 C53 19 46 11 53 8.5 C58 7 61 11 60 23 Z"
          fill={p.primary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path
          d="M60 23 C67 19 74 11 67 8.5 C62 7 59 11 60 23 Z"
          fill={p.primary}
          fillOpacity="0.92"
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path
          d="M60 23 C51 22 44 26 48 33 C52 37.5 59 35 60 23 Z"
          fill={p.primary}
          fillOpacity="0.95"
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path
          d="M60 23 C69 22 76 26 72 33 C68 37.5 61 35 60 23 Z"
          fill={p.primary}
          fillOpacity="0.9"
          stroke={p.ink}
          strokeWidth="1.05"
        />

        {/* Subtle petal fold highlights */}
        <path d="M53.5 14 C55 16 56.5 18.5 58 21" fill="none" stroke={p.highlight} strokeWidth="0.75" strokeOpacity="0.75" />
        <path d="M66.5 14 C65 16 63.5 18.5 62 21" fill="none" stroke={p.highlight} strokeWidth="0.75" strokeOpacity="0.75" />

        {/* Dark remembrance center disk and subtle stamen ring */}
        <circle cx="60" cy="23" r="4.3" fill={p.accent} stroke={p.ink} strokeWidth="0.9" />
        <circle cx="60" cy="23" r="2.1" fill="none" stroke={p.highlight} strokeWidth="0.6" strokeDasharray="1.1 1.4" />
      </g>
    ),
  },

  'd-day': {
    light: {
      primary: '#b08c44',
      secondary: '#49624e',
      accent: '#3b4f68',
      highlight: '#ead9ae',
      ink: '#354354',
    },
    dark: {
      primary: '#d9b86c',
      secondary: '#7a9c80',
      accent: '#7a95b5',
      highlight: '#f0e0b6',
      ink: '#9bb0c9',
    },
    render: (p) => (
      <g>
        {renderLaurelArc('left', p.secondary, p.ink, 1.08)}
        {renderLaurelArc('right', p.secondary, p.ink, 1.08)}

        {/* Fine circular honor seal */}
        <circle cx="60" cy="22.5" r="13.8" fill={p.accent} fillOpacity="0.14" stroke={p.ink} strokeWidth="1.05" />
        <circle cx="60" cy="22.5" r="11.6" fill="none" stroke={p.primary} strokeWidth="0.75" strokeOpacity="0.85" />

        {/* Solemn faceted five-point honor star */}
        <polygon
          points={starPoints(60, 22.5, 11.2, 4.6)}
          fill={p.primary}
          fillOpacity="0.92"
          stroke={p.ink}
          strokeWidth="1.05"
        />
        {/* Inner facet lines */}
        <path
          d="M60 11.3 L60 22.5 M70.6 19.1 L60 22.5 M66.6 31.6 L60 22.5 M53.4 31.6 L60 22.5 M49.4 19.1 L60 22.5"
          stroke={p.highlight}
          strokeWidth="0.75"
          strokeOpacity="0.85"
        />

        {/* Small maritime slate ribbon tie beneath */}
        <path d="M55 39.5 L60 37.5 L65 39.5 L62.5 41.5 L60 40 L57.5 41.5 Z" fill={p.accent} stroke={p.ink} strokeWidth="0.75" />
      </g>
    ),
  },

  'flag-day': {
    light: {
      primary: '#334d73',
      secondary: '#a33b40',
      accent: '#b58f43',
      highlight: '#ede5d5',
      ink: '#263a57',
    },
    dark: {
      primary: '#7a9ac7',
      secondary: '#d46e73',
      accent: '#dbb96e',
      highlight: '#d9d1be',
      ink: '#9bb5d9',
    },
    render: (p) => {
      const ringStars = Array.from({ length: 13 }, (_, idx) => {
        const angle = -Math.PI / 2 + (idx * 2 * Math.PI) / 13;
        const cx = 60 + 18.2 * Math.cos(angle);
        const cy = 24 + 17.2 * Math.sin(angle);
        return { cx, cy, key: idx };
      });
      return (
        <g>
          {/* Flanking folded heritage ribbon tails */}
          <path
            d="M36 22 L20 22 L24 25 L20 28 L36 28 Z"
            fill={p.highlight}
            fillOpacity="0.75"
            stroke={p.ink}
            strokeWidth="0.95"
          />
          <path
            d="M84 22 L100 22 L96 25 L100 28 L84 28 Z"
            fill={p.highlight}
            fillOpacity="0.75"
            stroke={p.ink}
            strokeWidth="0.95"
          />
          <line x1="25" y1="25" x2="35" y2="25" stroke={p.secondary} strokeWidth="0.9" />
          <line x1="85" y1="25" x2="95" y2="25" stroke={p.secondary} strokeWidth="0.9" />

          {/* 13-star colonial ring */}
          {ringStars.map((star) => (
            <polygon
              key={star.key}
              points={starPoints(star.cx, star.cy, 2.05, 0.85)}
              fill={p.accent}
            />
          ))}

          {/* Centered heritage shield */}
          <path
            d="M51 14.5 L69 14.5 L69 24.8 C69 30.2 64.8 33.8 60 35.8 C55.2 33.8 51 30.2 51 24.8 Z"
            fill={p.highlight}
            stroke={p.ink}
            strokeWidth="1.15"
          />
          <path d="M51.5 15 L68.5 15 L68.5 21.5 L51.5 21.5 Z" fill={p.primary} />
          <line x1="55" y1="21.5" x2="55" y2="31.8" stroke={p.secondary} strokeWidth="1.7" />
          <line x1="60" y1="21.5" x2="60" y2="34.8" stroke={p.secondary} strokeWidth="1.7" />
          <line x1="65" y1="21.5" x2="65" y2="31.8" stroke={p.secondary} strokeWidth="1.7" />
          <circle cx="56" cy="18.3" r="0.85" fill={p.highlight} />
          <circle cx="60" cy="18.3" r="0.85" fill={p.highlight} />
          <circle cx="64" cy="18.3" r="0.85" fill={p.highlight} />
        </g>
      );
    },
  },

  'fathers-day': {
    light: {
      primary: '#446348',
      secondary: '#8c5d37',
      accent: '#b08946',
      highlight: '#cfb694',
      ink: '#2e4231',
    },
    dark: {
      primary: '#75a17a',
      secondary: '#c48e60',
      accent: '#d6b46e',
      highlight: '#d9c5a7',
      ink: '#95b89a',
    },
    render: (p) => (
      <g>
        {/* Subtle heraldic scroll bar beneath */}
        <path d="M36 39 C48 42 72 42 84 39" fill="none" stroke={p.accent} strokeWidth="1.1" />

        {/* Symmetrical lobed oak leaves fanning outward */}
        {(['left', 'right'] as const).map((side) => (
          <g
            key={side}
            transform={side === 'right' ? 'translate(120 0) scale(-1 1)' : undefined}
          >
            <path
              d="M57 32 C48 33 41 31 35 28 C37 25 35 23 31 23 C33 19 31 17 26 17 C29 13 33 12 36 14 C37 11 41 11 43 14 C46 13 50 16 50 20 C53 22 55 26 57 32 Z"
              fill={p.primary}
              fillOpacity="0.86"
              stroke={p.ink}
              strokeWidth="1.05"
            />
            <path d="M55 30 C46 26 39 22 31 18" fill="none" stroke={p.highlight} strokeWidth="0.8" strokeOpacity="0.8" />
          </g>
        ))}

        {/* Twin heraldic acorns at center */}
        <path d="M60 36 L60 29 M60 32 L54.5 27.5 M60 32 L65.5 27.5" stroke={p.ink} strokeWidth="1.15" />

        {/* Left acorn */}
        <g transform="translate(54.5 23) rotate(-18)">
          <ellipse cx="0" cy="4.2" rx="4.2" ry="5.5" fill={p.secondary} stroke={p.ink} strokeWidth="1" />
          <path d="M-4.8 1.5 C-4.8 -2.8 4.8 -2.8 4.8 1.5 Z" fill={p.highlight} stroke={p.ink} strokeWidth="1" />
          <path d="M-2.5 -0.8 L-1 1.2 M0.5 -1.3 L2 1.2 M2.5 -0.6 L0.5 1.2" stroke={p.ink} strokeWidth="0.6" />
          <path d="M0 9.7 L0 11" stroke={p.ink} strokeWidth="0.9" />
        </g>

        {/* Right acorn */}
        <g transform="translate(65.5 23) rotate(18)">
          <ellipse cx="0" cy="4.2" rx="4.2" ry="5.5" fill={p.secondary} stroke={p.ink} strokeWidth="1" />
          <path d="M-4.8 1.5 C-4.8 -2.8 4.8 -2.8 4.8 1.5 Z" fill={p.highlight} stroke={p.ink} strokeWidth="1" />
          <path d="M-2.5 -0.8 L-1 1.2 M0.5 -1.3 L2 1.2 M2.5 -0.6 L0.5 1.2" stroke={p.ink} strokeWidth="0.6" />
          <path d="M0 9.7 L0 11" stroke={p.ink} strokeWidth="0.9" />
        </g>
      </g>
    ),
  },

  juneteenth: {
    light: {
      primary: '#b88635',
      secondary: '#a33b3b',
      accent: '#3a5578',
      highlight: '#eed9a8',
      ink: '#594224',
    },
    dark: {
      primary: '#deb262',
      secondary: '#d66d6d',
      accent: '#7d9ec9',
      highlight: '#f2e0b6',
      ink: '#c4a87e',
    },
    render: (p) => (
      <g>
        {renderLaurelArc('left', p.accent, p.ink, 1.08)}
        {renderLaurelArc('right', p.accent, p.ink, 1.08)}

        {/* Radiating celestial rays above horizon */}
        <path
          d="M60 17 L60 7 M54 18.5 L48.5 10.5 M66 18.5 L71.5 10.5 M49.5 22 L41 17 M70.5 22 L79 17 M47.5 26.5 L38 25 M72.5 26.5 L82 25"
          stroke={p.primary}
          strokeWidth="1.05"
        />

        {/* Rising sun half-disk & inner glow */}
        <path
          d="M46 31 A14 14 0 0 1 74 31 Z"
          fill={p.highlight}
          fillOpacity="0.65"
          stroke={p.primary}
          strokeWidth="1.05"
        />

        {/* Classic five-point starburst at the sun's heart */}
        <polygon
          points={starPoints(60, 23.5, 6.2, 2.5)}
          fill={p.secondary}
          fillOpacity="0.9"
          stroke={p.ink}
          strokeWidth="0.85"
        />

        {/* Gentle horizon arc */}
        <path d="M32 32.5 Q60 28.5 88 32.5" fill="none" stroke={p.ink} strokeWidth="1.25" />
        <path d="M40 35.8 Q60 32.8 80 35.8" fill="none" stroke={p.accent} strokeWidth="0.95" strokeOpacity="0.75" />
      </g>
    ),
  },

  'independence-day': {
    light: {
      primary: '#314b70',
      secondary: '#a63a3f',
      accent: '#b38d42',
      highlight: '#efe8d8',
      ink: '#243854',
    },
    dark: {
      primary: '#7898c4',
      secondary: '#d66c71',
      accent: '#d9b86c',
      highlight: '#d9d1be',
      ink: '#9ab4d6',
    },
    render: (p) => (
      <g>
        {/* Subtle horizontal olive-and-ribbon tails */}
        <path d="M42 25 L24 22 L28 26 L24 30 L42 29" fill={p.secondary} fillOpacity="0.22" stroke={p.ink} strokeWidth="0.9" />
        <path d="M78 25 L96 22 L92 26 L96 30 L78 29" fill={p.secondary} fillOpacity="0.22" stroke={p.ink} strokeWidth="0.9" />

        {/* Pleated colonial rosette behind shield */}
        <polygon
          points={starPoints(60, 24, 17.5, 14.2, 12)}
          fill={p.accent}
          fillOpacity="0.25"
          stroke={p.accent}
          strokeWidth="1"
        />

        {/* Pointed colonial heritage shield */}
        <path
          d="M49 12.5 C53 14 57 14 60 12.2 C63 14 67 14 71 12.5 L71 25 C71 31.2 65.5 35.8 60 38.2 C54.5 35.8 49 31.2 49 25 Z"
          fill={p.highlight}
          stroke={p.ink}
          strokeWidth="1.2"
        />
        <path d="M49.6 13.4 C53.4 14.6 57.2 14.6 60 13 C62.8 14.6 66.6 14.6 70.4 13.4 L70.4 21.2 L49.6 21.2 Z" fill={p.primary} />

        {/* Muted vertical stripes */}
        <line x1="53.5" y1="21.2" x2="53.5" y2="32.4" stroke={p.secondary} strokeWidth="1.8" />
        <line x1="57.8" y1="21.2" x2="57.8" y2="36.2" stroke={p.secondary} strokeWidth="1.8" />
        <line x1="62.2" y1="21.2" x2="62.2" y2="36.2" stroke={p.secondary} strokeWidth="1.8" />
        <line x1="66.5" y1="21.2" x2="66.5" y2="32.4" stroke={p.secondary} strokeWidth="1.8" />

        {/* Three crisp stars in the blue chief */}
        <polygon points={starPoints(54.2, 17.6, 1.9, 0.8)} fill={p.highlight} />
        <polygon points={starPoints(60, 17.3, 2.2, 0.9)} fill={p.highlight} />
        <polygon points={starPoints(65.8, 17.6, 1.9, 0.8)} fill={p.highlight} />
      </g>
    ),
  },

  'labor-day': {
    light: {
      primary: '#b58c40',
      secondary: '#475d73',
      accent: '#8f6238',
      highlight: '#ead7a7',
      ink: '#473e34',
    },
    dark: {
      primary: '#dbb76a',
      secondary: '#82a0bd',
      accent: '#c79463',
      highlight: '#f0dfb5',
      ink: '#b5a796',
    },
    render: (p) => (
      <g>
        {/* Subtle artisan gear ring behind sheaf */}
        <polygon
          points={starPoints(60, 24, 16.5, 13.8, 12)}
          fill={p.secondary}
          fillOpacity="0.18"
          stroke={p.secondary}
          strokeWidth="1.05"
        />
        <circle cx="60" cy="24" r="10.8" fill="none" stroke={p.secondary} strokeWidth="0.9" strokeOpacity="0.8" />

        {/* Bound wheat sheaf */}
        <path d="M56 39 C57 31 54 20 48 11" fill="none" stroke={p.ink} strokeWidth="1.05" />
        <path d="M60 40 L60 8" fill="none" stroke={p.ink} strokeWidth="1.15" />
        <path d="M64 39 C63 31 66 20 72 11" fill="none" stroke={p.ink} strokeWidth="1.05" />

        {/* Wheat kernels along left, center, and right stalks */}
        {[
          [51, 16, -24],
          [53, 21, -18],
          [55, 26, -12],
          [60, 12, 0],
          [60, 17.5, 0],
          [60, 23, 0],
          [69, 16, 24],
          [67, 21, 18],
          [65, 26, 12],
        ].map(([x, y, rot], idx) => (
          <g key={idx} transform={`translate(${x} ${y}) rotate(${rot})`}>
            <ellipse cx="-2.1" cy="0" rx="1.6" ry="3.1" transform="rotate(-20 -2.1 0)" fill={p.primary} stroke={p.ink} strokeWidth="0.65" />
            <ellipse cx="2.1" cy="0" rx="1.6" ry="3.1" transform="rotate(20 2.1 0)" fill={p.highlight} stroke={p.ink} strokeWidth="0.65" />
          </g>
        ))}

        {/* Warm chestnut sheaf binding band */}
        <rect x="54.2" y="29.5" width="11.6" height="3.2" rx="1.3" fill={p.accent} stroke={p.ink} strokeWidth="0.9" />

        {/* Flanking artisan compass diamond accents */}
        <polygon points="34,24 37.5,21.5 41,24 37.5,26.5" fill="none" stroke={p.secondary} strokeWidth="0.95" />
        <polygon points="79,24 82.5,21.5 86,24 82.5,26.5" fill="none" stroke={p.secondary} strokeWidth="0.95" />
      </g>
    ),
  },

  'patriots-day': {
    light: {
      primary: '#354f73',
      secondary: '#4d6953',
      accent: '#a13f45',
      highlight: '#d4dfe8',
      ink: '#283b57',
    },
    dark: {
      primary: '#7d9ec9',
      secondary: '#7ea686',
      accent: '#d4747a',
      highlight: '#a9bfd4',
      ink: '#9db7d9',
    },
    render: (p) => (
      <g>
        {/* Gentle olive sprig interlacing horizontally */}
        <path d="M24 29 C39 27 49 26 60 26 C71 26 81 27 96 29" fill="none" stroke={p.secondary} strokeWidth="1.15" />
        {[
          [32, 27.5, -24],
          [39, 26.8, 22],
          [46, 26.2, -20],
          [74, 26.2, 20],
          [81, 26.8, -22],
          [88, 27.5, 24],
        ].map(([x, y, rot], idx) => (
          <ellipse
            key={idx}
            cx={x}
            cy={y}
            rx="3.4"
            ry="1.55"
            transform={`rotate(${rot} ${x} ${y})`}
            fill={p.secondary}
            fillOpacity="0.82"
            stroke={p.ink}
            strokeWidth="0.6"
          />
        ))}

        {/* Dignified folded remembrance ribbon */}
        {/* Back loop */}
        <path
          d="M54 14.5 C54 9.5 66 9.5 66 14.5 C66 19.5 62.5 23.5 59.5 27.5 L54.5 24 C57.2 20.5 61.5 17 61.5 14.5 C61.5 12.2 58.5 12.2 58.5 14.5"
          fill={p.primary}
          fillOpacity="0.85"
          stroke={p.ink}
          strokeWidth="1.1"
        />
        {/* Left crossing tail */}
        <path
          d="M54 14.5 C54 20 58 25.5 67 37.5 L62.5 39.5 C55 29.5 50 22 50 15 C50 11 54 11 54 14.5 Z"
          fill={p.primary}
          stroke={p.ink}
          strokeWidth="1.1"
        />
        {/* Right crossing tail */}
        <path
          d="M66 14.5 C66 20 62 25.5 53 37.5 L57.5 39.5 C65 29.5 70 22 70 15 C70 11 66 11 66 14.5 Z"
          fill={p.highlight}
          fillOpacity="0.72"
          stroke={p.ink}
          strokeWidth="1.1"
        />
        {/* Subtle crimson inner remembrance trim */}
        <path d="M55.2 35.8 L64.8 22.8" stroke={p.accent} strokeWidth="1" strokeOpacity="0.85" />
      </g>
    ),
  },

  'constitution-day': {
    light: {
      primary: '#e8dcc2',
      secondary: '#8c5634',
      accent: '#b08a42',
      highlight: '#f7f1e3',
      ink: '#47392b',
    },
    dark: {
      primary: '#cfc2a5',
      secondary: '#c48962',
      accent: '#d9b66c',
      highlight: '#e3d8bf',
      ink: '#b8a58f',
    },
    render: (p) => (
      <g>
        {/* Unfurled parchment scroll body */}
        <path
          d="M30 14 L84 14 C87.5 14 89 16 89 18.5 L89 33 C89 35.5 87 37 84 37 L30 37 C27 37 25 35.5 25 33 L25 18.5 C25 16 26.5 14 30 14 Z"
          fill={p.primary}
          fillOpacity="0.9"
          stroke={p.ink}
          strokeWidth="1.15"
        />
        {/* Rolled scroll ends */}
        <path
          d="M25 17 C21.5 17 20 19.5 20 22 C20 24.5 22 25.5 24.5 25.5 L24.5 34.5 C24.5 36.8 27 38.5 29.5 38.5 C32 38.5 33.5 36.8 33.5 34.5 L33.5 14"
          fill={p.highlight}
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path
          d="M89 17 C92.5 17 94 19.5 94 22 C94 24.5 92 25.5 89.5 25.5 L89.5 34.5 C89.5 36.8 87 38.5 84.5 38.5 C82 38.5 80.5 36.8 80.5 34.5 L80.5 14"
          fill={p.highlight}
          stroke={p.ink}
          strokeWidth="1.05"
        />

        {/* Delicate script lines on parchment */}
        <path d="M39 20 L66 20 M39 24.5 L63 24.5 M39 29 L56 29" stroke={p.ink} strokeWidth="0.9" strokeOpacity="0.7" />

        {/* Small embossed wax seal */}
        <circle cx="42.5" cy="33.2" r="2.7" fill={p.secondary} stroke={p.ink} strokeWidth="0.75" />
        <circle cx="42.5" cy="33.2" r="1.2" fill="none" stroke={p.highlight} strokeWidth="0.6" />

        {/* Fine-nibbed feather quill pen resting diagonally */}
        <path
          d="M62 34.5 L65.5 31.2 C72 24.5 80 15.5 90.5 8.5 C89 16 83 24 72 29.5 L66.5 32.2 Z"
          fill={p.highlight}
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path d="M60.5 36 L89 9.5" stroke={p.accent} strokeWidth="1.1" />
        <path d="M77 18 L79.5 19.5 M82 13.5 L84.2 15.2 M72 22.8 L74.5 24.5" stroke={p.ink} strokeWidth="0.7" strokeOpacity="0.6" />
      </g>
    ),
  },

  'indigenous-peoples-day': {
    light: {
      primary: '#a8553a',
      secondary: '#3d7073',
      accent: '#b88b3d',
      highlight: '#e8d7b7',
      ink: '#4f3428',
    },
    dark: {
      primary: '#d68265',
      secondary: '#6ea8ab',
      accent: '#deb566',
      highlight: '#decba8',
      ink: '#b89886',
    },
    render: (p) => (
      <g>
        {/* Horizontal woven geometric step-fret bars and diamond accents */}
        <line x1="18" y1="24" x2="43" y2="24" stroke={p.ink} strokeWidth="1.05" />
        <line x1="77" y1="24" x2="102" y2="24" stroke={p.ink} strokeWidth="1.05" />
        <polygon points="24,24 29,20 34,24 29,28" fill={p.secondary} fillOpacity="0.82" stroke={p.ink} strokeWidth="0.9" />
        <polygon points="86,24 91,20 96,24 91,28" fill={p.secondary} fillOpacity="0.82" stroke={p.ink} strokeWidth="0.9" />
        <polygon points="27.5,24 29,22.5 30.5,24 29,25.5" fill={p.highlight} />
        <polygon points="89.5,24 91,22.5 92.5,24 91,25.5" fill={p.highlight} />

        {/* Subtle diagonal geometric sun rays */}
        <path
          d="M49 13 L45 9 M71 13 L75 9 M49 35 L45 39 M71 35 L75 39"
          stroke={p.accent}
          strokeWidth="1.15"
        />

        {/* Woven circular sun medallion */}
        <circle cx="60" cy="24" r="15.2" fill={p.highlight} fillOpacity="0.4" stroke={p.ink} strokeWidth="1.2" />
        <circle cx="60" cy="24" r="11.5" fill={p.primary} fillOpacity="0.85" stroke={p.ink} strokeWidth="1" />
        <polygon points="60,14.5 69.5,24 60,33.5 50.5,24" fill={p.accent} fillOpacity="0.9" stroke={p.ink} strokeWidth="0.9" />
        <circle cx="60" cy="24" r="4.2" fill={p.secondary} stroke={p.highlight} strokeWidth="0.95" />
        <circle cx="60" cy="24" r="1.6" fill={p.highlight} />

        {/* Cardinal diamond accents (N, S, E, W) */}
        <polygon points="60,5 62.6,8.2 60,11.4 57.4,8.2" fill={p.primary} stroke={p.ink} strokeWidth="0.8" />
        <polygon points="60,36.6 62.6,39.8 60,43 57.4,39.8" fill={p.primary} stroke={p.ink} strokeWidth="0.8" />
        <polygon points="41.2,24 44.4,21.4 47.6,24 44.4,26.6" fill={p.accent} stroke={p.ink} strokeWidth="0.8" />
        <polygon points="72.4,24 75.6,21.4 78.8,24 75.6,26.6" fill={p.accent} stroke={p.ink} strokeWidth="0.8" />
      </g>
    ),
  },

  halloween: {
    light: {
      primary: '#b8612b',
      secondary: '#4c6648',
      accent: '#8c5230',
      highlight: '#df9962',
      ink: '#52311d',
    },
    dark: {
      primary: '#db884f',
      secondary: '#7da378',
      accent: '#bd7e55',
      highlight: '#edb382',
      ink: '#bfa088',
    },
    render: (p) => (
      <g>
        {/* Curling botanical pumpkin vines */}
        <path
          d="M46 31 C38 30 33 25 28 21 C25 18.5 21 19.5 21.5 22.5 C22 25 25.5 25 26 22.8"
          fill="none"
          stroke={p.secondary}
          strokeWidth="1.15"
        />
        <path
          d="M74 31 C82 30 87 25 92 21 C95 18.5 99 19.5 98.5 22.5 C98 25 94.5 25 94 22.8"
          fill="none"
          stroke={p.secondary}
          strokeWidth="1.15"
        />

        {/* Pair of botanical autumn oak leaves beside base */}
        <path
          d="M47 36 C41 38 34 38 29 34 C32 32 32 29 35 28 C37 30 41 29 44 31 Z"
          fill={p.accent}
          fillOpacity="0.72"
          stroke={p.ink}
          strokeWidth="0.85"
        />
        <path
          d="M73 36 C79 38 86 38 91 34 C88 32 88 29 85 28 C83 30 79 29 76 31 Z"
          fill={p.accent}
          fillOpacity="0.72"
          stroke={p.ink}
          strokeWidth="0.85"
        />

        {/* Curved woody stem */}
        <path
          d="M58.2 17 C58 12.5 60.5 9 64.5 8.5 C63.5 11.5 62.5 14 62.2 17 Z"
          fill={p.accent}
          stroke={p.ink}
          strokeWidth="1.05"
        />

        {/* Heirloom ribbed pumpkin — purely botanical, no face */}
        <ellipse cx="49.5" cy="27.5" rx="6.8" ry="10.2" fill={p.primary} fillOpacity="0.82" stroke={p.ink} strokeWidth="1.05" />
        <ellipse cx="70.5" cy="27.5" rx="6.8" ry="10.2" fill={p.primary} fillOpacity="0.82" stroke={p.ink} strokeWidth="1.05" />
        <ellipse cx="54.2" cy="27.5" rx="7.2" ry="11.2" fill={p.primary} fillOpacity="0.92" stroke={p.ink} strokeWidth="1.05" />
        <ellipse cx="65.8" cy="27.5" rx="7.2" ry="11.2" fill={p.primary} fillOpacity="0.92" stroke={p.ink} strokeWidth="1.05" />
        <ellipse cx="60" cy="27.8" rx="6.4" ry="11.6" fill={p.highlight} fillOpacity="0.85" stroke={p.ink} strokeWidth="1.15" />

        {/* Subtle botanical rib contour line */}
        <path d="M58 18 C56.8 23.5 56.8 31.5 58 37" fill="none" stroke={p.primary} strokeWidth="0.8" strokeOpacity="0.65" />
      </g>
    ),
  },

  'veterans-day': {
    light: {
      primary: '#354e6b',
      secondary: '#9c3c40',
      accent: '#b08b43',
      highlight: '#e3d6b8',
      ink: '#283a50',
    },
    dark: {
      primary: '#7a9ac0',
      secondary: '#cf7074',
      accent: '#d9b86c',
      highlight: '#e8dbc0',
      ink: '#9cb5d4',
    },
    render: (p) => (
      <g>
        {/* Folded heritage chevron ribbon wings */}
        <path
          d="M22 25 L49 18 L49 30 L26 33 L29 29 Z"
          fill={p.primary}
          fillOpacity="0.85"
          stroke={p.ink}
          strokeWidth="1.05"
        />
        <path
          d="M98 25 L71 18 L71 30 L94 33 L91 29 Z"
          fill={p.primary}
          fillOpacity="0.85"
          stroke={p.ink}
          strokeWidth="1.05"
        />
        {/* Crimson heritage ribbon stripes */}
        <path d="M27 28.2 L48 22.8" stroke={p.secondary} strokeWidth="1.6" />
        <path d="M93 28.2 L72 22.8" stroke={p.secondary} strokeWidth="1.6" />

        {/* Lower folded V-chevron */}
        <path
          d="M47 29.5 L60 39 L73 29.5 L69 27 L60 33.5 L51 27 Z"
          fill={p.secondary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="1"
        />

        {/* Centered circular honor medallion & five-point star */}
        <circle cx="60" cy="22" r="12.2" fill={p.highlight} fillOpacity="0.92" stroke={p.ink} strokeWidth="1.2" />
        <circle cx="60" cy="22" r="9.8" fill="none" stroke={p.accent} strokeWidth="0.9" />
        <polygon
          points={starPoints(60, 22, 8.2, 3.4)}
          fill={p.accent}
          stroke={p.ink}
          strokeWidth="0.95"
        />
      </g>
    ),
  },

  thanksgiving: {
    light: {
      primary: '#946338',
      secondary: '#b86630',
      accent: '#b8903e',
      highlight: '#dcc08d',
      ink: '#4f351e',
    },
    dark: {
      primary: '#c79463',
      secondary: '#db8c55',
      accent: '#deb866',
      highlight: '#e3c99b',
      ink: '#b89d82',
    },
    render: (p) => (
      <g>
        {/* Arching golden wheat stalks fanning from basket */}
        <path d="M46 25 C37 19 30 15 22 14" fill="none" stroke={p.accent} strokeWidth="1.15" />
        <path d="M48 23 C41 15 36 11 29 9" fill="none" stroke={p.accent} strokeWidth="1.05" />
        <path d="M74 25 C83 19 90 15 98 14" fill="none" stroke={p.accent} strokeWidth="1.15" />
        <path d="M72 23 C79 15 84 11 91 9" fill="none" stroke={p.accent} strokeWidth="1.05" />
        {[
          [29, 15, -70],
          [34, 17, -60],
          [35, 11.5, -50],
          [91, 15, 70],
          [86, 17, 60],
          [85, 11.5, 50],
        ].map(([x, y, rot], idx) => (
          <ellipse
            key={idx}
            cx={x}
            cy={y}
            rx="1.5"
            ry="3.1"
            transform={`rotate(${rot} ${x} ${y})`}
            fill={p.accent}
            stroke={p.ink}
            strokeWidth="0.6"
          />
        ))}

        {/* Small autumn leaves flanking the basket */}
        <path
          d="M42 29 C35 31 29 29 26 25 C31 24 35 23 39 25 Z"
          fill={p.secondary}
          fillOpacity="0.72"
          stroke={p.ink}
          strokeWidth="0.8"
        />
        <path
          d="M78 29 C85 31 91 29 94 25 C89 24 85 23 81 25 Z"
          fill={p.secondary}
          fillOpacity="0.72"
          stroke={p.ink}
          strokeWidth="0.8"
        />

        {/* Overflowing harvest: heirloom gourd & orchard fruit */}
        <circle cx="51" cy="21" r="4.6" fill={p.accent} fillOpacity="0.88" stroke={p.ink} strokeWidth="0.95" />
        <circle cx="69" cy="21.5" r="4.3" fill={p.secondary} fillOpacity="0.85" stroke={p.ink} strokeWidth="0.95" />
        <ellipse cx="60" cy="20" rx="6.6" ry="6.2" fill={p.secondary} stroke={p.ink} strokeWidth="1.05" />
        <ellipse cx="60" cy="20" rx="2.8" ry="6.1" fill={p.highlight} fillOpacity="0.45" stroke={p.ink} strokeWidth="0.75" />
        <path d="M60 13.8 C60.2 11.5 61.5 10.2 63 10" fill="none" stroke={p.ink} strokeWidth="1.15" />

        {/* Woven harvest basket */}
        <path
          d="M41 24.5 L79 24.5 L74.5 37.5 C73.8 39.2 71.8 40 69.5 40 L50.5 40 C48.2 40 46.2 39.2 45.5 37.5 Z"
          fill={p.primary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="1.15"
        />
        {/* Braided basket rim */}
        <rect x="39.5" y="23" width="41" height="3.2" rx="1.5" fill={p.highlight} stroke={p.ink} strokeWidth="1" />
        {/* Woven willow lattice lines */}
        <path d="M44 30.5 L76 30.5 M46 35.2 L74 35.2" stroke={p.highlight} strokeWidth="0.8" strokeOpacity="0.8" />
        <path d="M51 26.2 L52.5 39.5 M60 26.2 L60 39.5 M69 26.2 L67.5 39.5" stroke={p.ink} strokeWidth="0.8" strokeOpacity="0.7" />
      </g>
    ),
  },

  'pearl-harbor-remembrance-day': {
    light: {
      primary: '#344d69',
      secondary: '#4d6958',
      accent: '#a88948',
      highlight: '#c7d6e3',
      ink: '#25374d',
    },
    dark: {
      primary: '#799bc0',
      secondary: '#7da68c',
      accent: '#d4b570',
      highlight: '#9ab7cf',
      ink: '#9bb4d1',
    },
    render: (p) => (
      <g>
        {renderLaurelArc('left', p.secondary, p.ink, 1.1)}
        {renderLaurelArc('right', p.secondary, p.ink, 1.1)}

        {/* Calm harbor wave arcs */}
        <path
          d="M28 37.5 Q36 34.5 44 37.5 T60 37.5 T76 37.5 T92 37.5"
          fill="none"
          stroke={p.highlight}
          strokeWidth="1.2"
        />
        <path
          d="M36 41 Q44 38.5 52 41 T68 41 T84 41"
          fill="none"
          stroke={p.primary}
          strokeWidth="0.9"
          strokeOpacity="0.75"
        />

        {/* Solemn maritime anchor */}
        <circle cx="60" cy="10.2" r="2.8" fill="none" stroke={p.accent} strokeWidth="1.4" />
        <line x1="60" y1="13" x2="60" y2="35.5" stroke={p.primary} strokeWidth="2.1" />
        <line x1="51.5" y1="17.2" x2="68.5" y2="17.2" stroke={p.accent} strokeWidth="1.7" />
        <circle cx="51" cy="17.2" r="1.2" fill={p.accent} />
        <circle cx="69" cy="17.2" r="1.2" fill={p.accent} />

        {/* Anchor crown and curved flukes */}
        <path
          d="M47 26.5 C47.8 32.8 53.2 36.2 60 36.2 C66.8 36.2 72.2 32.8 73 26.5"
          fill="none"
          stroke={p.primary}
          strokeWidth="2.1"
        />
        <polygon points="45.2,27.5 47.4,23.2 50,27" fill={p.primary} stroke={p.ink} strokeWidth="0.7" />
        <polygon points="74.8,27.5 72.6,23.2 70,27" fill={p.primary} stroke={p.ink} strokeWidth="0.7" />
        <circle cx="60" cy="36.2" r="1.35" fill={p.accent} />
      </g>
    ),
  },

  christmas: {
    light: {
      primary: '#2f5d46',
      secondary: '#a6323a',
      accent: '#b58f42',
      highlight: '#55856a',
      ink: '#1f3f2f',
    },
    dark: {
      primary: '#5f9a78',
      secondary: '#d96b73',
      accent: '#dbb96e',
      highlight: '#84bd9c',
      ink: '#8cbca0',
    },
    render: (p) => {
      const boughs = Array.from({ length: 12 }, (_, idx) => {
        const angle = (idx * 360) / 12;
        return { angle, key: idx };
      });
      return (
        <g>
          {/* Subtle horizontal evergreen pine accent twigs */}
          <path d="M40 24 L26 24 M34 24 L29 20 M34 24 L29 28" stroke={p.primary} strokeWidth="1" strokeOpacity="0.75" />
          <path d="M80 24 L94 24 M86 24 L91 20 M86 24 L91 28" stroke={p.primary} strokeWidth="1" strokeOpacity="0.75" />

          {/* Base evergreen wreath ring */}
          <circle cx="60" cy="23.5" r="13.5" fill="none" stroke={p.primary} strokeWidth="4.6" strokeOpacity="0.88" />
          <circle cx="60" cy="23.5" r="13.5" fill="none" stroke={p.ink} strokeWidth="0.85" strokeDasharray="3 2.5" />

          {/* Layered holly/pine leaf clusters around the wreath */}
          {boughs.map(({ angle, key }) => (
            <g key={key} transform={`translate(60 23.5) rotate(${angle}) translate(0 -13.5)`}>
              <path
                d="M-3.5 0 C-1.5 -3.4 2.2 -3.4 4.2 -0.4 C2.2 2.4 -1.5 2.4 -3.5 0 Z"
                fill={key % 2 === 0 ? p.highlight : p.primary}
                stroke={p.ink}
                strokeWidth="0.65"
              />
            </g>
          ))}

          {/* Holly berry accents around the wreath */}
          {[
            [47, 17],
            [48.8, 15.5],
            [73, 17],
            [71.2, 15.5],
            [47.5, 30.5],
            [72.5, 30.5],
            [60, 10],
          ].map(([cx, cy], idx) => (
            <circle key={idx} cx={cx} cy={cy} r="1.35" fill={p.secondary} stroke={p.ink} strokeWidth="0.45" />
          ))}

          {/* Subtle antique gold wreath ring shimmer */}
          <circle cx="60" cy="23.5" r="10.2" fill="none" stroke={p.accent} strokeWidth="0.7" strokeOpacity="0.75" />

          {/* Classic crimson ribbon bow at wreath base */}
          <path d="M58.5 36.5 L53.5 43.2 L57.2 42 L59.5 37.5" fill={p.secondary} stroke={p.ink} strokeWidth="0.75" />
          <path d="M61.5 36.5 L66.5 43.2 L62.8 42 L60.5 37.5" fill={p.secondary} stroke={p.ink} strokeWidth="0.75" />
          <path
            d="M59.5 36.5 C53.5 32.5 50 36.5 54 38.8 C56.2 39.8 58.2 38.2 59.5 36.5 Z"
            fill={p.secondary}
            stroke={p.ink}
            strokeWidth="0.85"
          />
          <path
            d="M60.5 36.5 C66.5 32.5 70 36.5 66 38.8 C63.8 39.8 61.8 38.2 60.5 36.5 Z"
            fill={p.secondary}
            stroke={p.ink}
            strokeWidth="0.85"
          />
          <circle cx="60" cy="36.5" r="1.9" fill={p.secondary} stroke={p.ink} strokeWidth="0.8" />
        </g>
      );
    },
  },

  'new-years': {
    light: {
      primary: '#b38b3d',
      secondary: '#3b4b63',
      accent: '#cfb06a',
      highlight: '#f2e5c2',
      ink: '#594624',
    },
    dark: {
      primary: '#dbb766',
      secondary: '#889db8',
      accent: '#ebd08d',
      highlight: '#f7eccd',
      ink: '#c4a86e',
    },
    render: (p) => (
      <g>
        {/* Art-deco geometric side chevron fans */}
        {(['left', 'right'] as const).map((side) => (
          <g
            key={side}
            transform={side === 'right' ? 'translate(120 0) scale(-1 1)' : undefined}
          >
            <path d="M43 24 L20 24" stroke={p.primary} strokeWidth="1" />
            <path d="M44 20.5 L26 14.5 M44 27.5 L26 33.5" stroke={p.accent} strokeWidth="0.9" />
            <path d="M37 19 L31 24 L37 29" fill="none" stroke={p.secondary} strokeWidth="1" />
            <polygon points="22,24 25,22 28,24 25,26" fill={p.primary} fillOpacity="0.85" />
          </g>
        ))}

        {/* Art-deco concentric stepped frame */}
        <circle cx="60" cy="24" r="15.5" fill={p.highlight} fillOpacity="0.28" stroke={p.primary} strokeWidth="1.05" />
        <polygon points="60,8.5 75.5,24 60,39.5 44.5,24" fill="none" stroke={p.secondary} strokeWidth="0.95" />
        <polygon points="60,12 72,24 60,36 48,24" fill={p.highlight} fillOpacity="0.5" stroke={p.primary} strokeWidth="0.85" />

        {/* Crisp eight-point champagne sunburst star */}
        <polygon
          points={starPoints(60, 24, 13.2, 4.2, 8)}
          fill={p.primary}
          fillOpacity="0.88"
          stroke={p.ink}
          strokeWidth="0.9"
        />
        <polygon
          points={starPoints(60, 24, 6.2, 2.2, 4)}
          fill={p.highlight}
          stroke={p.ink}
          strokeWidth="0.7"
        />
        <circle cx="60" cy="24" r="1.6" fill={p.secondary} />
      </g>
    ),
  },
};

export const SUPPORTED_THEME_MOTIFS: readonly string[] = Object.freeze(Object.keys(THEME_MOTIFS));

export function hasThemeMotif(themeName: string): boolean {
  return Object.prototype.hasOwnProperty.call(THEME_MOTIFS, themeName);
}

export function renderThemeMotif(
  themeName: string,
  darkMode: boolean,
  className?: string,
): ReactElement | null {
  if (!hasThemeMotif(themeName)) {
    return null;
  }

  const definition = THEME_MOTIFS[themeName];
  const palette = darkMode ? definition.dark : definition.light;

  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 120 48"
      aria-hidden="true"
      focusable="false"
      data-motif={themeName}
      className={className}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {definition.render(palette)}
    </svg>
  );
}
