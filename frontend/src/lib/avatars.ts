import teal from '../assets/robots/teal.webp';
import gold from '../assets/robots/gold.webp';
import steel from '../assets/robots/steel.webp';
import sky from '../assets/robots/sky.webp';
import peach from '../assets/robots/peach.webp';
import slate from '../assets/robots/slate.webp';
import tangerine from '../assets/robots/tangerine.webp';
import berry from '../assets/robots/berry.webp';
import overalls from '../assets/humans/overalls.webp';
import smock from '../assets/humans/smock.webp';
import headscarf from '../assets/humans/headscarf.webp';
import hoodie from '../assets/humans/hoodie.webp';
import apron from '../assets/humans/apron.webp';
import stripes from '../assets/humans/stripes.webp';
import beanie from '../assets/humans/beanie.webp';
import cardigan from '../assets/humans/cardigan.webp';
import type { Player } from './protocol';

export interface AvatarInfo {
  key: string;
  src: string;
  /** Accent colour taken from the portrait's paintwork or clothes. */
  color: string;
}

export interface RobotInfo extends AvatarInfo {
  /** Name of the AI character who looks like this robot. */
  name: string;
}

// Both rosters mirror backend/internal/game/characters.go: AI players are
// robots, each the matching character, and human players are people.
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

export const HUMANS: AvatarInfo[] = [
  { key: 'overalls', src: overalls, color: '#e8b33f' },
  { key: 'smock', src: smock, color: '#3f8a5a' },
  { key: 'headscarf', src: headscarf, color: '#8e4fc0' },
  { key: 'hoodie', src: hoodie, color: '#ee8a3c' },
  { key: 'apron', src: apron, color: '#4a78c2' },
  { key: 'stripes', src: stripes, color: '#c8473f' },
  { key: 'beanie', src: beanie, color: '#d6453d' },
  { key: 'cardigan', src: cardigan, color: '#c95a9e' },
];

const byKey = new Map<string, AvatarInfo>([...ROBOTS, ...HUMANS].map(a => [a.key, a]));

/** The portrait for an avatar key, falling back to a person chosen from a
 * seed (a player ID), so a player the server sent no avatar for still gets
 * one. AI players always come with their robot. */
export function avatar(key: string | undefined, seed = ''): AvatarInfo {
  const found = key ? byKey.get(key) : undefined;
  if (found) return found;
  let h = 0;
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return HUMANS[h % HUMANS.length];
}

export function avatarForPlayer(players: Player[], id: string): AvatarInfo {
  return avatar(players.find(p => p.id === id)?.avatar, id);
}
