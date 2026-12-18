import { useRef, useState, type CSSProperties } from 'react';

// Deterministic pseudo-random numbers, so decoration is the same on every render.
function rng(seed: number) {
  return () => {
    seed = (seed * 16807) % 2147483647;
    return (seed - 1) / 2147483646;
  };
}

/** A paint splat: a lumpy blob with a few droplets flung off it. */
function splatPath(seed: number): string {
  const rand = rng(seed);
  const lobes = 9 + Math.floor(rand() * 5);
  const pts: [number, number][] = [];
  for (let i = 0; i < lobes; i++) {
    const a = (i / lobes) * Math.PI * 2;
    const r = 34 + rand() * 14;
    pts.push([50 + Math.cos(a) * r, 50 + Math.sin(a) * r]);
  }
  // Smooth closed curve through the points.
  let d = '';
  for (let i = 0; i < pts.length; i++) {
    const p0 = pts[(i - 1 + pts.length) % pts.length];
    const p1 = pts[i];
    const p2 = pts[(i + 1) % pts.length];
    const p3 = pts[(i + 2) % pts.length];
    if (i === 0) d += `M${p1[0].toFixed(1)},${p1[1].toFixed(1)}`;
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
    d += `C${c1[0].toFixed(1)},${c1[1].toFixed(1)} ${c2[0].toFixed(1)},${c2[1].toFixed(1)} ${p2[0].toFixed(1)},${p2[1].toFixed(1)}`;
  }
  d += 'Z';
  for (let i = 0; i < 3; i++) {
    const a = rand() * Math.PI * 2;
    const r = 52 + rand() * 12;
    const s = 3 + rand() * 4;
    const x = 50 + Math.cos(a) * r, y = 50 + Math.sin(a) * r;
    d += `M${(x - s).toFixed(1)},${y.toFixed(1)}a${s.toFixed(1)},${s.toFixed(1)} 0 1,0 ${(2 * s).toFixed(1)},0a${s.toFixed(1)},${s.toFixed(1)} 0 1,0 ${(-2 * s).toFixed(1)},0`;
  }
  return d;
}

const SPLATS = [
  { seed: 7, color: 'var(--mustard)', x: '-4%', y: '8%', size: 220, rot: 10 },
  { seed: 21, color: 'var(--teal)', x: '88%', y: '4%', size: 180, rot: -20 },
  { seed: 42, color: 'var(--coral)', x: '92%', y: '62%', size: 240, rot: 35 },
  { seed: 99, color: 'var(--sky)', x: '-6%', y: '70%', size: 200, rot: -8 },
  { seed: 5, color: 'var(--plum)', x: '45%', y: '94%', size: 150, rot: 60 },
].map(s => ({ ...s, d: splatPath(s.seed) }));

const SPARKLES = [
  { x: '12%', y: '22%', c: 'var(--mustard)', d: 0 },
  { x: '83%', y: '18%', c: 'var(--teal)', d: 1.1 },
  { x: '70%', y: '80%', c: 'var(--coral)', d: 2.3 },
  { x: '24%', y: '86%', c: 'var(--sky)', d: 0.6 },
  { x: '94%', y: '44%', c: 'var(--mustard)', d: 1.7 },
  { x: '5%', y: '48%', c: 'var(--plum)', d: 2.9 },
  { x: '55%', y: '6%', c: 'var(--coral)', d: 3.6 },
];

/** Paint splats drifting behind everything, and twinkling pixel sparkles. */
export function Backdrop() {
  return (
    <div className="backdrop" aria-hidden="true">
      {SPLATS.map((s, i) => (
        <svg
          key={i}
          className="splat"
          viewBox="0 0 100 100"
          style={{ left: s.x, top: s.y, width: s.size, height: s.size, '--rot': `${s.rot}deg`, '--i': i } as CSSProperties}
        >
          <path d={s.d} fill={s.color} />
        </svg>
      ))}
      {SPARKLES.map((s, i) => (
        <span
          key={i}
          className="sparkle"
          style={{ left: s.x, top: s.y, '--sparkle': s.c, '--delay': `${s.d}s` } as CSSProperties}
        />
      ))}
    </div>
  );
}

const SWOOSH_COLORS = ['var(--mustard)', 'var(--teal)', 'var(--coral)'];
const SWOOSH_BRISTLES = 11;

/** One bristle of a brush stroke: a gentle curve across the screen, with its
 * width, colour and start delay (in seconds). */
type Bristle = { d: string; width: number; color: string; delay: number; streak?: boolean };

/**
 * Lays out three broad brush strokes across a w×h screen, each a bundle of
 * overlapping bristles. Once every bristle is painted on they cover the whole
 * screen, with a margin for their slant and bow; the bristles' staggered
 * timing gives each stroke a ragged, dry-brush head and tail.
 */
function swooshBristles(w: number, h: number, seed: number): Bristle[] {
  const rand = rng(seed);
  const rise = Math.min(w * 0.07, h * 0.12); // climbs to the right, like a swiping arm
  const bow = h * 0.025; // the ends sit lower than the middle
  const margin = rise * 0.6 + bow + h * 0.05;
  const overlap = h * 0.06;
  const band = (h + 2 * margin + 2 * overlap) / 3;
  const width = (band / SWOOSH_BRISTLES) * 2.1;
  const pad = width + 24; // keeps the round caps off-screen at either end
  const out: Bristle[] = [];
  SWOOSH_COLORS.forEach((color, b) => {
    const mid = -margin + band * (b + 0.5) - overlap * (b - 1);
    const tilt = rise * (0.85 + rand() * 0.3);
    const path = (y: number) => {
      const y0 = y + tilt / 2 + bow;
      const y2 = y - tilt / 2 + bow;
      const yc = 2 * y - (y0 + y2) / 2; // so the curve passes through y mid-screen
      return `M${-pad} ${y0.toFixed(1)}Q${w / 2} ${yc.toFixed(1)} ${w + pad} ${y2.toFixed(1)}`;
    };
    const start = b * 0.025;
    const inner = band - width;
    for (let i = 0; i < SWOOSH_BRISTLES; i++) {
      const tone = rand();
      out.push({
        d: path(mid - inner / 2 + (inner * i) / (SWOOSH_BRISTLES - 1)),
        width: width * (0.95 + rand() * 0.15),
        color: tone < 0.25 ? `color-mix(in srgb, ${color} 92%, white)`
          : tone > 0.8 ? `color-mix(in srgb, ${color} 93%, var(--ink))` : color,
        delay: start + rand() * 0.035,
      });
    }
    // Thin light and dark streaks left by single bristles
    for (let i = 0; i < 5; i++) {
      out.push({
        d: path(mid + (rand() - 0.5) * (band - width * 0.6)),
        width: 2 + rand() * Math.max(3, width * 0.08),
        color: i % 2 ? `color-mix(in srgb, ${color} 55%, white)` : `color-mix(in srgb, ${color} 70%, var(--ink))`,
        delay: start + rand() * 0.035,
        streak: true,
      });
    }
  });
  return out;
}

function SwooshStrokes() {
  const [{ w, h, bristles }] = useState(() => {
    const w = window.innerWidth;
    const h = window.innerHeight;
    return { w, h, bristles: swooshBristles(w, h, Math.floor(Math.random() * 1e6) + 1) };
  });
  return (
    <svg className="swoosh" viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none" aria-hidden="true">
      {bristles.map((s, i) => (
        <path
          key={i}
          className={`swoosh-bristle${s.streak ? ' swoosh-bristle--streak' : ''}`}
          d={s.d}
          pathLength={1}
          style={{ stroke: s.color, strokeWidth: s.width, animationDelay: `${s.delay}s` }}
        />
      ))}
    </svg>
  );
}

/** Three brush strokes paint across the screen whenever sceneKey changes
 * (but not when the page first loads), then lift off to reveal the new
 * scene. */
export function SceneSwoosh({ sceneKey }: { sceneKey: string }) {
  const first = useRef(sceneKey);
  const changed = useRef(false);
  if (sceneKey !== first.current) changed.current = true;
  if (!changed.current) return null;
  return <SwooshStrokes key={sceneKey} />;
}

const CONFETTI_COLORS = ['var(--mustard)', 'var(--teal)', 'var(--coral)', 'var(--sky)', 'var(--plum)', 'var(--tangerine)'];

/** A burst of confetti that falls once. */
export function Confetti({ pieces = 48 }: { pieces?: number }) {
  const [bits] = useState(() => {
    const rand = rng(Math.floor(Math.random() * 1e6) + 1);
    return Array.from({ length: pieces }, (_, i) => ({
      x: rand() * 100,
      delay: rand() * 0.8,
      dur: 2.4 + rand() * 1.6,
      spin: (rand() > 0.5 ? 1 : -1) * (360 + rand() * 720),
      sway: (rand() - 0.5) * 160,
      color: CONFETTI_COLORS[i % CONFETTI_COLORS.length],
      round: rand() > 0.6,
    }));
  });
  return (
    <div className="confetti" aria-hidden="true">
      {bits.map((b, i) => (
        <span
          key={i}
          className={`confetti-bit${b.round ? ' confetti-bit--round' : ''}`}
          style={{
            left: `${b.x}%`,
            background: b.color,
            '--delay': `${b.delay}s`,
            '--dur': `${b.dur}s`,
            '--spin': `${b.spin}deg`,
            '--sway': `${b.sway}px`,
          } as CSSProperties}
        />
      ))}
    </div>
  );
}

/** Three dots that bounce in turn, for "waiting…" text. */
export function Dots() {
  return (
    <span className="dots" aria-hidden="true">
      <span>.</span><span>.</span><span>.</span>
    </span>
  );
}
