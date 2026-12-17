import { useState } from 'react';

interface Props {
  onCreateGame: (name: string) => void;
  onJoinGame: (name: string, code: string) => void;
  error: string;
  pending: 'create' | 'join' | null;
}

export function Home({ onCreateGame, onJoinGame, error, pending }: Props) {
  const [joinCode] = useState(() => {
    const params = new URLSearchParams(window.location.search);
    // Keep only characters a game code can contain.
    return (params.get('join') || '').toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 5);
  });
  const [name, setName] = useState('');
  const [code, setCode] = useState(joinCode);
  const [mode, setMode] = useState<'menu' | 'create' | 'join'>(joinCode ? 'join' : 'menu');

  const handleCreate = () => {
    if (name.trim() && !pending) onCreateGame(name.trim());
  };

  const handleJoin = () => {
    if (name.trim() && code.trim() && !pending) onJoinGame(name.trim(), code.trim());
  };

  return (
    <div className="home">
      <h1 className="title">Drawl</h1>
      <p className="subtitle">A multiplayer drawing game</p>

      {error && <div className="error-msg">{error}</div>}

      {mode === 'menu' && (
        <div className="menu-buttons">
          <button className="btn btn-primary" onClick={() => setMode('create')}>
            Create Game
          </button>
          <button className="btn btn-secondary" onClick={() => setMode('join')}>
            Join Game
          </button>
        </div>
      )}

      {mode === 'create' && (
        <div className="form">
          <input
            type="text"
            placeholder="Your name"
            value={name}
            onChange={e => setName(e.target.value)}
            maxLength={20}
            autoFocus
            onKeyDown={e => e.key === 'Enter' && handleCreate()}
          />
          <div className="form-buttons">
            <button
              className="btn btn-primary"
              onClick={handleCreate}
              disabled={!name.trim() || !!pending}
              aria-busy={pending === 'create'}
            >
              {pending === 'create' ? <><span className="btn-spinner" aria-hidden="true" />Creating…</> : 'Create'}
            </button>
            <button className="btn btn-ghost" onClick={() => setMode('menu')} disabled={!!pending}>
              Back
            </button>
          </div>
        </div>
      )}

      {mode === 'join' && (
        <div className="form">
          <input
            type="text"
            placeholder="Your name"
            value={name}
            onChange={e => setName(e.target.value)}
            maxLength={20}
            autoFocus
          />
          <input
            type="text"
            placeholder="Game code"
            value={code}
            onChange={e => setCode(e.target.value.toUpperCase())}
            maxLength={5}
            onKeyDown={e => e.key === 'Enter' && handleJoin()}
          />
          <div className="form-buttons">
            <button
              className="btn btn-primary"
              onClick={handleJoin}
              disabled={!name.trim() || !code.trim() || !!pending}
              aria-busy={pending === 'join'}
            >
              {pending === 'join' ? <><span className="btn-spinner" aria-hidden="true" />Joining…</> : 'Join'}
            </button>
            <button className="btn btn-ghost" onClick={() => setMode('menu')} disabled={!!pending}>
              Back
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
