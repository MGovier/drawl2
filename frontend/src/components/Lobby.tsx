import { useState, type CSSProperties } from 'react';
import { Player } from '../lib/protocol';
import { PlayerList } from './PlayerList';
import { LogoBadge } from './Logo';
import { Dots } from './Decor';
import { CheckIcon, LinkIcon, PlayIcon, RobotIcon } from './Icons';

const MAX_PLAYERS = 8;

interface Props {
  code: string;
  players: Player[];
  hostId: string;
  playerId: string;
  onStart: () => void;
  onAddAI: () => void;
  onKick: (id: string) => void;
}

export function Lobby({ code, players, hostId, playerId, onStart, onAddAI, onKick }: Props) {
  const isHost = playerId === hostId;
  const hostName = players.find(p => p.id === hostId)?.name || 'the host';
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'failed'>('idle');

  const shareLink = `${window.location.origin}/?join=${encodeURIComponent(code)}`;

  const handleCopyLink = async () => {
    try {
      // navigator.clipboard is undefined outside secure contexts (plain http).
      if (!navigator.clipboard) throw new Error('clipboard unavailable');
      await navigator.clipboard.writeText(shareLink);
      setCopyState('copied');
      setTimeout(() => setCopyState('idle'), 2000);
    } catch {
      // Show the link so it can be copied by hand.
      setCopyState('failed');
    }
  };

  return (
    <main className="screen lobby">
      <header className="screen-header"><LogoBadge /></header>
      <h1 className="sr-only">Game lobby</h1>

      <section className="panel panel--taped code-panel" aria-labelledby="code-label">
        <p className="eyebrow" id="code-label">Room code</p>
        <div className="code-row">
          <div className="code-tiles">
            <span className="sr-only">{code.split('').join(' ')}</span>
            {code.split('').map((ch, i) => (
              <span key={i} className="code-tile" style={{ '--i': i } as CSSProperties} aria-hidden="true">{ch}</span>
            ))}
          </div>
          <button
            className={`btn btn-icon btn-sky copy-btn${copyState === 'copied' ? ' copy-btn--done' : ''}`}
            onClick={handleCopyLink}
            aria-label={copyState === 'copied' ? 'Invite link copied' : 'Copy invite link'}
            title={copyState === 'copied' ? 'Copied!' : 'Copy invite link'}
          >
            {copyState === 'copied' ? <CheckIcon /> : <LinkIcon />}
          </button>
        </div>
        <p className="code-hint muted" aria-live="polite">
          {copyState === 'copied' ? 'Invite link copied. Send it to your friends!' : 'Share the code, or copy the invite link.'}
        </p>
        {copyState === 'failed' && (
          <input
            className="share-link"
            type="text"
            value={shareLink}
            readOnly
            autoFocus
            onFocus={e => e.target.select()}
            aria-label="Invite link"
          />
        )}
      </section>

      <section className="panel lobby-players" aria-labelledby="painters-title">
        <div className="lobby-players-head">
          <h2 id="painters-title">Painters</h2>
          <span className="player-count" aria-label={`${players.length} of ${MAX_PLAYERS} players`}>
            {players.length}<span aria-hidden="true"> / </span>{MAX_PLAYERS}
          </span>
        </div>
        <PlayerList
          players={players}
          hostId={hostId}
          playerId={playerId}
          isHost={isHost}
          onKick={onKick}
          slots={MAX_PLAYERS}
        />
      </section>

      {isHost ? (
        <div className="lobby-actions">
          <button
            className="btn btn-primary btn-big"
            onClick={onStart}
            disabled={players.length < 2}
            aria-describedby={players.length < 2 ? 'start-hint' : undefined}
          >
            <PlayIcon /> Start painting!
          </button>
          <button
            className="btn btn-teal btn-big"
            onClick={onAddAI}
            disabled={players.length >= MAX_PLAYERS}
          >
            <RobotIcon /> Add a robot
          </button>
          {players.length < 2 && (
            <p id="start-hint" className="lobby-hint muted">You need at least 2 painters. Invite a friend or add a robot.</p>
          )}
        </div>
      ) : (
        <p className="lobby-waiting" role="status">
          Waiting for {hostName} to start<Dots />
        </p>
      )}
    </main>
  );
}
