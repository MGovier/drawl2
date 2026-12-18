import teal from '../assets/robots/teal.webp';
import gold from '../assets/robots/gold.webp';
import steel from '../assets/robots/steel.webp';
import sky from '../assets/robots/sky.webp';
import peach from '../assets/robots/peach.webp';
import slate from '../assets/robots/slate.webp';
import tangerine from '../assets/robots/tangerine.webp';
import berry from '../assets/robots/berry.webp';
import type { Player } from './protocol';

export interface RobotInfo {
  key: string;
  src: string;
  /** Accent colour taken from the robot's paintwork. */
  color: string;
  /** Name of the AI character who looks like this robot. */
  name: string;
}

// The roster mirrors backend/internal/game/characters.go, which gives every
// player one of these avatars and AI players the matching character.
export const ROBOTS: RobotInfo[] = [
  { key: 'teal', src: teal, color: '#3fb59b', name: 'Bristle' },
  { key: 'gold', src: gold, color: '#e8b33f', name: 'Pixel' },
  { key: 'steel', src: steel, color: '#a3acb1', name: 'Clunk' },
  { key: 'sky', src: sky, color: '#6fb3d6', name: 'Doodle' },
  { key: 'peach', src: peach, color: '#e9a066', name: 'Blaze' },
  { key: 'slate', src: slate, color: '#8d8f88', name: 'Sprocket' },
  { key: 'tangerine', src: tangerine, color: '#ee8a3c', name: 'Rusty' },
  { key: 'berry', src: berry, color: '#d0617f', name: 'Mallet' },
];

const byKey = new Map(ROBOTS.map(r => [r.key, r]));

/** The robot for an avatar key, falling back to one chosen from a seed (a
 * player ID), so a player the server sent no avatar for still gets one. */
export function robot(avatar: string | undefined, seed = ''): RobotInfo {
  const found = avatar ? byKey.get(avatar) : undefined;
  if (found) return found;
  let h = 0;
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return ROBOTS[h % ROBOTS.length];
}

export function robotForPlayer(players: Player[], id: string): RobotInfo {
  return robot(players.find(p => p.id === id)?.avatar, id);
}
