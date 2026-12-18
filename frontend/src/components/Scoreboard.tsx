import type { CSSProperties } from 'react';
import { Player } from '../lib/protocol';
import { avatar } from '../lib/avatars';
import { Avatar } from './Avatar';
import { CrownIcon } from './Icons';

interface Props {
  players: Player[];
  scores: Record<string, number>;
  playerId?: string;
}

export function Scoreboard({ players, scores, playerId }: Props) {
  const sorted = [...players].sort((a, b) => (scores[b.id] || 0) - (scores[a.id] || 0));
  const top = sorted.length ? scores[sorted[0].id] || 0 : 0;

  return (
    <aside className="scoreboard panel" aria-labelledby="scoreboard-title">
      <h2 id="scoreboard-title" className="scoreboard-title">Leaderboard</h2>
      <ol className="scoreboard-list">
        {sorted.map((p, i) => {
          const score = scores[p.id] || 0;
          const leader = top > 0 && score === top;
          return (
            <li
              key={p.id}
              className={`scoreboard-row${leader ? ' scoreboard-row--leader' : ''}${p.id === playerId ? ' scoreboard-row--you' : ''}`}
              style={{ '--i': i, '--accent': avatar(p.avatar, p.id).color } as CSSProperties}
            >
              <span className="scoreboard-rank">
                {leader ? <><CrownIcon size={20} /><span className="sr-only">Leader, rank {i + 1}</span></> : i + 1}
              </span>
              <Avatar avatar={p.avatar} seed={p.id} size={34} motion={leader ? 'hop' : 'still'} />
              <span className="scoreboard-name">
                {p.name}
                {p.id === playerId && <span className="sr-only"> (you)</span>}
              </span>
              <span className="scoreboard-score" key={score}>
                {score}<span className="sr-only"> {score === 1 ? 'point' : 'points'}</span>
              </span>
            </li>
          );
        })}
      </ol>
    </aside>
  );
}
