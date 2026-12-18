import { useEffect, useRef, useState } from 'react';

/** When to swap scenes: while the paint strokes all cover the screen. In
 * decor.css's swoosh, the last stroke arrives at 0.06s + 32% of 0.65s (268ms)
 * and the first starts leaving at 68% of 0.65s (442ms). */
export const SCENE_COVER_MS = 350;

const reducedMotion = () => window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;

/**
 * Delays a change of scene until the paint swoosh has covered the screen.
 *
 * While `key` matches the scene on screen, `view` is simply `value`. When
 * `key` changes, `view` stays on the last value of the old scene (so the old
 * screen keeps showing, untouched, as the paint sweeps in) and switches to
 * the new value once the paint covers everything; the strokes then sweep off
 * to reveal it. With reduced motion there's no swoosh, so it switches at once.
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
