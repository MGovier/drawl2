import { useEffect, useRef, useState } from 'react';

/** When to swap scenes: while the brush strokes all cover the screen. In
 * decor.css's brush animation, the bristles cover every screen shape from
 * about 275ms until their tails start crossing it at about 350–425ms
 * (sooner on very wide screens); swapping early in that window leaves slack
 * for a slow render of the new scene. */
export const SCENE_COVER_MS = 290;

const reducedMotion = () => window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;

/**
 * Delays a change of scene until the brush strokes have covered the screen.
 *
 * While `key` matches the scene on screen, `view` is simply `value`. When
 * `key` changes, `view` stays on the last value of the old scene (so the old
 * screen keeps showing, untouched, as the paint sweeps in) and switches to
 * the new value once the paint covers everything; the strokes then lift off,
 * their tails crossing the screen to reveal it. With reduced motion there's
 * no swoosh, so it switches at once.
 */
export function useSceneTransition<T>(value: T, key: string) {
  const [shownKey, setShownKey] = useState(key);
  const lastOfShown = useRef(value);
  const settled = key === shownKey;
  if (settled) lastOfShown.current = value;

  useEffect(() => {
    if (key === shownKey) return;
    const t = setTimeout(() => {
      setShownKey(key);
      // The new scene starts at the top, out of sight under the paint.
      window.scrollTo(0, 0);
    }, reducedMotion() ? 0 : SCENE_COVER_MS);
    return () => clearTimeout(t);
  }, [key, shownKey]);

  return { view: settled ? value : lastOfShown.current, changing: !settled };
}
