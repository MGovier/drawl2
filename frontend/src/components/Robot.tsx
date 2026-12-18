import type { CSSProperties } from 'react';
import { robot } from '../lib/robots';

export type RobotMotion = 'idle' | 'hop' | 'drop' | 'paint' | 'dizzy' | 'still';

interface Props {
  avatar?: string;
  /** Picks a robot when there's no avatar, e.g. a player ID. */
  seed?: string;
  size?: number | string;
  motion?: RobotMotion;
  /** Seconds to offset the animation by, so a row of robots don't move in step. */
  delay?: number;
  flip?: boolean;
  className?: string;
  /** Robots are decoration beside a name unless given a label. */
  label?: string;
}

/** A robot standing on its own little shadow, animated. */
export function Robot({ avatar, seed, size = 64, motion = 'idle', delay = 0, flip, className = '', label }: Props) {
  const r = robot(avatar, seed);
  const style = {
    '--robot-size': typeof size === 'number' ? `${size}px` : size,
    '--robot-delay': `${delay}s`,
    '--robot-color': r.color,
  } as CSSProperties;
  return (
    <span
      className={`robot robot--${motion}${flip ? ' robot--flip' : ''} ${className}`}
      style={style}
      role={label ? 'img' : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
    >
      <span className="robot-shadow" />
      <span className="robot-body">
        <img src={r.src} alt="" draggable={false} />
      </span>
    </span>
  );
}
