import type { CSSProperties } from 'react';
import { avatar as avatarInfo } from '../lib/avatars';

export type AvatarMotion = 'idle' | 'hop' | 'drop' | 'paint' | 'dizzy' | 'still';

interface Props {
  avatar?: string;
  /** Picks a portrait when there's no avatar, e.g. a player ID. */
  seed?: string;
  size?: number | string;
  motion?: AvatarMotion;
  /** Seconds to offset the animation by, so a row of avatars don't move in step. */
  delay?: number;
  flip?: boolean;
  className?: string;
  /** Avatars are decoration beside a name unless given a label. */
  label?: string;
}

/** A player's portrait (a person or a robot) standing on its own little
 * shadow, animated. */
export function Avatar({ avatar, seed, size = 64, motion = 'idle', delay = 0, flip, className = '', label }: Props) {
  const a = avatarInfo(avatar, seed);
  const style = {
    '--avatar-size': typeof size === 'number' ? `${size}px` : size,
    '--avatar-delay': `${delay}s`,
    '--avatar-color': a.color,
  } as CSSProperties;
  return (
    <span
      className={`avatar avatar--${motion}${flip ? ' avatar--flip' : ''} ${className}`}
      style={style}
      role={label ? 'img' : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
    >
      <span className="avatar-shadow" />
      <span className="avatar-body">
        <img src={a.src} alt="" draggable={false} />
      </span>
    </span>
  );
}
