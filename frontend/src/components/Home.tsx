import { useState, type CSSProperties } from 'react';
import { LogoHero } from './Logo';
import { Avatar } from './Avatar';
import { ROBOTS } from '../lib/avatars';
import { BrushIcon, PlusIcon } from './Icons';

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
    <main className="screen home">
      <LogoHero />
      <p className="tagline">
        Draw it. Guess it. <span className="tagline-pop">Watch it go wrong.</span>
      </p>

      <div className="home-stage">
        <Avatar avatar="teal" size={118} motion="hop" className="home-robot home-robot--left" />
        <Avatar avatar="berry" size={110} motion="hop" delay={1.5} flip className="home-robot home-robot--right" />

        <section className="panel panel--taped home-card" aria-label={mode === 'menu' ? 'Start playing' : mode === 'create' ? 'Create a game' : 'Join a game'}>
          {error && <div className="alert" role="alert">{error}</div>}

          {mode === 'menu' && (
            <div className="home-step" key="menu">
              <button className="btn btn-primary btn-big btn-block" onClick={() => setMode('create')}>
                <BrushIcon /> Create a game
              </button>
              <button className="btn btn-teal btn-big btn-block" onClick={() => setMode('join')}>
                <PlusIcon /> Join a game
              </button>
            </div>
          )}

          {mode === 'create' && (
            <form
              className="home-step"
              key="create"
              onSubmit={e => { e.preventDefault(); handleCreate(); }}
            >
              <h2 className="home-step-title">New game</h2>
              <label className="field">
                <span className="field-label">Your name</span>
                <input
                  type="text"
                  placeholder="e.g. Picasso"
                  value={name}
                  onChange={e => setName(e.target.value)}
                  maxLength={20}
                  autoFocus
                  autoComplete="nickname"
                />
              </label>
              <div className="form-buttons">
                <button
                  type="submit"
                  className="btn btn-primary btn-block"
                  disabled={!name.trim() || !!pending}
                  aria-busy={pending === 'create'}
                >
                  {pending === 'create' ? <><span className="btn-spinner" aria-hidden="true" />Setting up…</> : 'Create'}
                </button>
                <button type="button" className="btn btn-ghost" onClick={() => setMode('menu')} disabled={!!pending}>
                  Back
                </button>
              </div>
            </form>
          )}

          {mode === 'join' && (
            <form
              className="home-step"
              key="join"
              onSubmit={e => { e.preventDefault(); handleJoin(); }}
            >
              <h2 className="home-step-title">Join a game</h2>
              <label className="field">
                <span className="field-label">Your name</span>
                <input
                  type="text"
                  placeholder="e.g. Picasso"
                  value={name}
                  onChange={e => setName(e.target.value)}
                  maxLength={20}
                  autoFocus
                  autoComplete="nickname"
                />
              </label>
              <label className="field">
                <span className="field-label">Game code</span>
                <input
                  type="text"
                  className="code-input"
                  placeholder="ABCDE"
                  value={code}
                  onChange={e => setCode(e.target.value.toUpperCase())}
                  maxLength={5}
                  autoComplete="off"
                  autoCapitalize="characters"
                  spellCheck={false}
                />
              </label>
              <div className="form-buttons">
                <button
                  type="submit"
                  className="btn btn-teal btn-block"
                  disabled={!name.trim() || !code.trim() || !!pending}
                  aria-busy={pending === 'join'}
                >
                  {pending === 'join' ? <><span className="btn-spinner" aria-hidden="true" />Joining…</> : 'Join'}
                </button>
                <button type="button" className="btn btn-ghost" onClick={() => setMode('menu')} disabled={!!pending}>
                  Back
                </button>
              </div>
            </form>
          )}
        </section>
      </div>

      <ol className="how-to">
        <li><span className="how-to-num">1</span><span><strong>Draw</strong> a silly secret word</span></li>
        <li><span className="how-to-num">2</span><span><strong>Guess</strong> what someone else drew</span></li>
        <li><span className="how-to-num">3</span><span><strong>Laugh</strong> at how far it drifted</span></li>
      </ol>

      <section className="crew" aria-labelledby="crew-title">
        <h2 id="crew-title" className="eyebrow">Meet the robot painters</h2>
        <ul className="crew-list">
          {ROBOTS.map((r, i) => (
            <li key={r.key} className="crew-member" style={{ '--i': i } as CSSProperties}>
              <Avatar avatar={r.key} size={64} motion="idle" delay={i * 0.37} />
              <span className="crew-name">{r.name}</span>
            </li>
          ))}
        </ul>
        <p className="crew-note muted">Need more players? Add these robots to your game. Each one draws and guesses in its own style.</p>
      </section>
    </main>
  );
}
