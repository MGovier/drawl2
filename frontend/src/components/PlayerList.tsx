import type { CSSProperties } from 'react';
import { Player, PLAYER_AI } from '../lib/protocol';
import { avatar } from '../lib/avatars';
import { Avatar } from './Avatar';
import { CloseIcon, CrownIcon } from './Icons';

interface Props {
  players: Player[];
  hostId: string;
  playerId: string;
  isHost: boolean;
  onKick?: (id: string) => void;
  /** Show this many slots, the empty ones waiting for a player. */
  slots?: number;
}

export function PlayerList({ players, hostId, playerId, isHost, onKick, slots = players.length }: Props) {
  const empty = Math.max(0, slots - players.length);
  return (
    <ul className="player-slots">
      {players.map(p => {
        const a = avatar(p.avatar, p.id);
        const isAI = p.type === PLAYER_AI;
        return (
          <li
            key={p.id}
            className={`player-slot${p.id === playerId ? ' player-slot--you' : ''}`}
            style={{ '--accent': a.color } as CSSProperties}
          >
            <Avatar avatar={p.avatar} seed={p.id} size={72} motion="drop" delay={p.index * 0.4} />
            <span className="player-slot-name">{p.name}</span>
            {isAI && p.tagline && <span className="player-slot-tagline">{p.tagline}</span>}
            <span className="player-slot-badges">
              {p.id === hostId && <span className="badge badge-host"><CrownIcon /> Host</span>}
              {isAI && <span className="badge badge-ai">Robot</span>}
              {p.id === playerId && <span className="badge badge-you">You</span>}
            </span>
            {isHost && p.id !== playerId && onKick && (
              <button
                className="kick-btn"
                onClick={() => onKick(p.id)}
                aria-label={`Remove ${p.name}`}
                title={`Remove ${p.name}`}
              >
                <CloseIcon size={16} />
              </button>
            )}
          </li>
        );
      })}
      {Array.from({ length: empty }, (_, i) => (
        <li key={`empty-${i}`} className="player-slot player-slot--empty" aria-hidden="true">
          <span className="empty-silhouette" />
          <span className="player-slot-name">Free easel</span>
        </li>
      ))}
    </ul>
  );
}
