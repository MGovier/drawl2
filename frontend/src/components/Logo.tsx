import d from '../assets/logo/logo-d.webp';
import r from '../assets/logo/logo-r.webp';
import a from '../assets/logo/logo-a.webp';
import w from '../assets/logo/logo-w.webp';
import l from '../assets/logo/logo-l.webp';
import full from '../assets/logo/logo-full.webp';
import type { CSSProperties } from 'react';

// Each letter's box within the whole logo, in percent, as cut from the
// original artwork.
const LETTERS = [
  { src: d, left: 0, top: 7.74, width: 22.83 },
  { src: r, left: 23.13, top: 9.75, width: 17.36 },
  { src: a, left: 40.77, top: 0, width: 18.47 },
  { src: w, left: 56.49, top: 9.17, width: 26.86 },
  { src: l, left: 82.83, top: 9.75, width: 17.17 },
];

/** The big title: each letter drops in, then bobs on its own. */
export function LogoHero() {
  return (
    <h1 className="logo-hero">
      <span className="sr-only">Drawl</span>
      {LETTERS.map((letter, i) => (
        <span
          key={i}
          className="logo-letter"
          style={{
            left: `${letter.left}%`,
            top: `${letter.top}%`,
            width: `${letter.width}%`,
            '--i': i,
          } as CSSProperties}
        >
          <img src={letter.src} alt="" draggable={false} />
        </span>
      ))}
    </h1>
  );
}

/** The logo in one piece, for screen headers. */
export function LogoBadge() {
  return <img src={full} alt="Drawl" className="logo-badge" draggable={false} />;
}
