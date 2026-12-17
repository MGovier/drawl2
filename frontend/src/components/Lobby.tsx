import { useState } from 'react';
import { Player } from '../lib/protocol';
import { PlayerList } from './PlayerList';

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
    <div className="lobby">
      <h2>Game Lobby</h2>
      <div className="game-code">
        <span className="code-label">Code:</span>
        <span className="code-value">{code}</span>
        <button
          className={`btn-icon${copyState === 'copied' ? ' btn-icon-done' : ''}`}
          onClick={handleCopyLink}
          aria-label={copyState === 'copied' ? 'Invite link copied' : 'Copy invite link'}
          title={copyState === 'copied' ? 'Copied!' : 'Copy invite link'}
        >
          {copyState === 'copied' ? <CheckIcon /> : <LinkIcon />}
        </button>
      </div>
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
      <p className="player-count">{players.length} / 8 players</p>

      <PlayerList
        players={players}
        hostId={hostId}
        playerId={playerId}
        isHost={isHost}
        onKick={onKick}
      />

      {isHost && (
        <div className="lobby-actions">
          <button
            className="btn btn-primary"
            onClick={onStart}
            disabled={players.length < 2}
          >
            Start Game
          </button>
          <button
            className="btn btn-secondary"
            onClick={onAddAI}
            disabled={players.length >= 8}
          >
            Add AI Player
          </button>
        </div>
      )}
      {!isHost && <p className="waiting-text">Waiting for host to start...</p>}
    </div>
  );
}

function LinkIcon() {
  return (
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor"
      strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
      <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
    </svg>
  );
}

function CheckIcon() {
  return (
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor"
      strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <polyline points="20 6 9 17 4 12" />
    </svg>
  );
}
