import { useCallback, useEffect, useState } from 'react';
import { useWebSocket, CLOSE_CONNECTED_ELSEWHERE, CLOSE_TOO_MANY_MESSAGES } from './hooks/useWebSocket';
import { useGameState } from './hooks/useGameState';
import { useSceneTransition } from './hooks/useSceneTransition';
import { Home } from './components/Home';
import { Lobby } from './components/Lobby';
import { GamePlay } from './components/GamePlay';
import { Reveal } from './components/Reveal';
import { AIError } from './components/AIError';
import { Backdrop, SceneSwoosh } from './components/Decor';
import { Avatar } from './components/Avatar';
import {
  MSG_ADD_AI, MSG_START_GAME, MSG_SUBMIT_DRAWING,
  MSG_SUBMIT_GUESS, MSG_KICK_PLAYER,
  MSG_SUBMIT_VOTES, MSG_PLAY_AGAIN,
} from './lib/protocol';

export default function App() {
  const [state, dispatch] = useGameState();

  // True from the moment the player submits on the home screen until the
  // server's first game state moves them off it (or an error comes back).
  const [pending, setPending] = useState<'create' | 'join' | null>(null);
  const [reconnecting, setReconnecting] = useState(false);

  useEffect(() => {
    if (state.error || state.screen !== 'home') setPending(null);
  }, [state.error, state.screen]);

  const { connect, send, disconnect } = useWebSocket(
    useCallback((msg) => dispatch({ type: 'ws_message', msg }), [dispatch]),
    {
      onReconnecting: () => setReconnecting(true),
      onReconnected: () => setReconnecting(false),
      onLost: (reason) => {
        setReconnecting(false);
        dispatch({
          type: 'connection_lost',
          message: reason === CLOSE_CONNECTED_ELSEWHERE
            ? 'You opened this game in another tab or window'
            : reason === CLOSE_TOO_MANY_MESSAGES
              ? 'Disconnected for sending too many messages'
              : 'Lost connection to the game',
        });
      },
    },
  );

  const enterGame = async (kind: 'create' | 'join', url: string, body: object) => {
    setPending(kind);
    dispatch({ type: 'clear_error' });
    try {
      const res = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Something went wrong, please try again');
      return data;
    } catch (e) {
      const message = e instanceof TypeError ? 'Could not reach the server' : (e as Error).message;
      dispatch({ type: 'ws_message', msg: { type: 'error', data: { message } } });
      return null;
    }
  };

  const handleCreateGame = async (name: string) => {
    const data = await enterGame('create', '/api/games', { playerName: name });
    if (!data) return;
    dispatch({ type: 'set_connection', code: data.code, playerId: data.playerId });
    connect(data.token, data.code);
  };

  const handleJoinGame = async (name: string, code: string) => {
    const data = await enterGame('join', '/api/games/join', { playerName: name, code });
    if (!data) return;
    dispatch({ type: 'set_connection', code, playerId: data.playerId });
    connect(data.token, code);
  };

  const handleGoHome = () => {
    disconnect();
    setReconnecting(false);
    window.history.replaceState({}, '', '/');
    dispatch({ type: 'set_screen', screen: 'home' });
  };

  // A new scene (a new screen, or a new turn) gets a paint swoosh, and only
  // appears once the paint has covered the old one.
  const sceneKey = state.screen === 'playing' ? `playing:${state.round}` : state.screen;
  const { view, changing } = useSceneTransition(state, sceneKey);
  const me = state.players.find(p => p.id === state.playerId);

  return (
    <>
      <Backdrop />
      <SceneSwoosh sceneKey={sceneKey} />
      {/* The old scene can't be used while it's being painted over. */}
      <div className="app" inert={changing}>
        {reconnecting && state.screen !== 'home' && (
          <div className="toast" role="status">
            <Avatar avatar={me?.avatar} seed={state.playerId} size={36} motion="dizzy" />
            Connection lost. Reconnecting…
            <span className="btn-spinner" aria-hidden="true" />
          </div>
        )}

        {view.screen === 'home' && (
          <Home
            onCreateGame={handleCreateGame}
            onJoinGame={handleJoinGame}
            error={view.error}
            pending={pending}
          />
        )}

        {view.screen === 'lobby' && (
          <Lobby
            code={view.code}
            players={view.players}
            hostId={view.hostId}
            playerId={view.playerId}
            onStart={() => send(MSG_START_GAME)}
            onAddAI={() => send(MSG_ADD_AI)}
            onKick={(id) => send(MSG_KICK_PLAYER, { playerId: id })}
          />
        )}

        {view.screen === 'playing' && (
          <GamePlay
            round={view.round}
            totalRounds={view.totalRounds}
            turnType={view.turnType}
            prompt={view.prompt}
            timeRemaining={view.timeRemaining}
            timeLimit={view.timeLimit}
            waiting={view.waiting}
            players={view.players}
            playerId={view.playerId}
            onSubmitDrawing={(drawing) => send(MSG_SUBMIT_DRAWING, { drawing })}
            onSubmitGuess={(guess) => send(MSG_SUBMIT_GUESS, { guess })}
          />
        )}

        {view.screen === 'reveal' && (
          <Reveal
            chains={view.chains}
            players={view.players}
            scores={view.scores}
            playerId={view.playerId}
            hostId={view.hostId}
            favDrawing={view.favDrawing}
            votingDone={view.votingDone}
            waiting={view.waiting}
            onSubmitVotes={(successChains, favDrawing) => send(MSG_SUBMIT_VOTES, { successChains, favDrawing })}
            onPlayAgain={() => send(MSG_PLAY_AGAIN)}
            onHome={handleGoHome}
          />
        )}

        {view.screen === 'ai_error' && (
          <AIError
            message={view.aiError}
            onRestart={handleGoHome}
          />
        )}
      </div>
    </>
  );
}
