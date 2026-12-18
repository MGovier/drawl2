import { useCallback, useEffect, useState } from 'react';
import { useWebSocket, CLOSE_CONNECTED_ELSEWHERE } from './hooks/useWebSocket';
import { useGameState } from './hooks/useGameState';
import { Home } from './components/Home';
import { Lobby } from './components/Lobby';
import { GamePlay } from './components/GamePlay';
import { Reveal } from './components/Reveal';
import { AIError } from './components/AIError';
import { Backdrop, SceneSwoosh } from './components/Decor';
import { Robot } from './components/Robot';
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

  // A new scene (a new screen, or a new turn) gets a paint swoosh.
  const sceneKey = state.screen === 'playing' ? `playing:${state.round}` : state.screen;
  const me = state.players.find(p => p.id === state.playerId);

  return (
    <>
      <Backdrop />
      <SceneSwoosh sceneKey={sceneKey} />
      <div className="app">
        {reconnecting && state.screen !== 'home' && (
          <div className="toast" role="status">
            <Robot avatar={me?.avatar} seed={state.playerId} size={36} motion="dizzy" />
            Connection lost. Reconnecting…
            <span className="btn-spinner" aria-hidden="true" />
          </div>
        )}

        {state.screen === 'home' && (
          <Home
            onCreateGame={handleCreateGame}
            onJoinGame={handleJoinGame}
            error={state.error}
            pending={pending}
          />
        )}

        {state.screen === 'lobby' && (
          <Lobby
            code={state.code}
            players={state.players}
            hostId={state.hostId}
            playerId={state.playerId}
            onStart={() => send(MSG_START_GAME)}
            onAddAI={() => send(MSG_ADD_AI)}
            onKick={(id) => send(MSG_KICK_PLAYER, { playerId: id })}
          />
        )}

        {state.screen === 'playing' && (
          <GamePlay
            round={state.round}
            totalRounds={state.totalRounds}
            turnType={state.turnType}
            prompt={state.prompt}
            timeRemaining={state.timeRemaining}
            timeLimit={state.timeLimit}
            waiting={state.waiting}
            players={state.players}
            playerId={state.playerId}
            onSubmitDrawing={(drawing) => send(MSG_SUBMIT_DRAWING, { drawing })}
            onSubmitGuess={(guess) => send(MSG_SUBMIT_GUESS, { guess })}
          />
        )}

        {state.screen === 'reveal' && (
          <Reveal
            chains={state.chains}
            players={state.players}
            scores={state.scores}
            playerId={state.playerId}
            hostId={state.hostId}
            favDrawing={state.favDrawing}
            votingDone={state.votingDone}
            waiting={state.waiting}
            onSubmitVotes={(successChains, favDrawing) => send(MSG_SUBMIT_VOTES, { successChains, favDrawing })}
            onPlayAgain={() => send(MSG_PLAY_AGAIN)}
            onHome={handleGoHome}
          />
        )}

        {state.screen === 'ai_error' && (
          <AIError
            message={state.aiError}
            onRestart={handleGoHome}
          />
        )}
      </div>
    </>
  );
}
