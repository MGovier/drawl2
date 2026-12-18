import { useRef, useEffect, useState, type CSSProperties } from 'react';
import { Player, TURN_DRAW } from '../lib/protocol';
import { DrawingCanvas, DrawingCanvasHandle } from './DrawingCanvas';
import { GuessInput, GuessInputHandle } from './GuessInput';
import { Timer } from './Timer';
import { Avatar } from './Avatar';
import { Dots } from './Decor';
import easel from '../assets/easel.webp';

interface Props {
  round: number;
  totalRounds: number;
  turnType: number;
  prompt: string;
  timeRemaining: number;
  timeLimit: number;
  waiting: boolean;
  players: Player[];
  playerId: string;
  onSubmitDrawing: (dataUrl: string) => void;
  onSubmitGuess: (guess: string) => void;
}

export function GamePlay({
  round, totalRounds, turnType, prompt,
  timeRemaining, timeLimit, waiting, players, playerId,
  onSubmitDrawing, onSubmitGuess,
}: Props) {
  const canvasRef = useRef<DrawingCanvasHandle>(null);
  const guessRef = useRef<GuessInputHandle>(null);
  const me = players.find(p => p.id === playerId);
  const drawing = turnType === TURN_DRAW;

  // When the clock runs out, hand in whatever's there. The server waits a
  // moment past the deadline for it before filling in a blank.
  useEffect(() => {
    if (timeRemaining > 0 || waiting) return;
    if (turnType === TURN_DRAW) canvasRef.current?.submitNow();
    else guessRef.current?.submitNow();
  }, [timeRemaining, waiting, turnType]);

  return (
    <main className="screen gameplay">
      <h1 className="sr-only">
        Round {round + 1} of {totalRounds}: {drawing ? 'draw' : 'guess'}
      </h1>
      <div className="hud panel">
        <div className="hud-round">
          <span className="eyebrow">Round {round + 1} of {totalRounds}</span>
          <ol className="round-pips" aria-hidden="true">
            {Array.from({ length: totalRounds }, (_, i) => (
              <li
                key={i}
                className={`round-pip${i < round ? ' round-pip--done' : ''}${i === round ? ' round-pip--now' : ''}`}
                style={{ '--i': i } as CSSProperties}
              />
            ))}
          </ol>
        </div>
        <span className={`mode-badge mode-badge--${drawing ? 'draw' : 'guess'}`} key={`${round}-${turnType}`}>
          {drawing ? 'Draw!' : 'Guess!'}
        </span>
        <Timer remaining={timeRemaining} total={timeLimit} />
      </div>

      {waiting ? (
        <Waiting avatar={me?.avatar} seed={playerId} />
      ) : drawing ? (
        <DrawingCanvas key={round} ref={canvasRef} prompt={prompt} onSubmit={onSubmitDrawing} />
      ) : (
        <GuessInput key={round} ref={guessRef} drawingDataUrl={prompt} onSubmit={onSubmitGuess} />
      )}
    </main>
  );
}

const QUIPS = [
  'Stick figures are a valid art style.',
  'Somewhere, a robot is drawing a horse badly.',
  'Squinting at it helps. Probably.',
  'Every masterpiece started as a scribble.',
  'Legs are optional. So are arms.',
  'Rumour has it Mallet only owns a hammer.',
  'Abstract art counts. Tell them it\'s abstract.',
];

function Waiting({ avatar, seed }: { avatar?: string; seed: string }) {
  const [quip, setQuip] = useState(() => Math.floor(Math.random() * QUIPS.length));
  useEffect(() => {
    const t = setInterval(() => setQuip(q => (q + 1) % QUIPS.length), 4500);
    return () => clearInterval(t);
  }, []);

  return (
    <section className="waiting panel panel--taped" role="status">
      <div className="waiting-scene" aria-hidden="true">
        <img src={easel} alt="" className="waiting-easel" />
        <Avatar avatar={avatar} seed={seed} size={120} motion="paint" />
      </div>
      <p className="waiting-title">Waiting for the other painters<Dots /></p>
      <p className="waiting-quip muted" key={quip} aria-hidden="true">{QUIPS[quip]}</p>
    </section>
  );
}
