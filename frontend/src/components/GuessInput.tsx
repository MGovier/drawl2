import { useState, useImperativeHandle, forwardRef } from 'react';
import { CheckIcon } from './Icons';

export interface GuessInputHandle {
  /** Sends whatever has been typed, e.g. when time runs out. */
  submitNow: () => void;
}

interface Props {
  drawingDataUrl: string;
  onSubmit: (guess: string) => void;
}

export const GuessInput = forwardRef<GuessInputHandle, Props>(function GuessInput({ drawingDataUrl, onSubmit }, ref) {
  const [guess, setGuess] = useState('');

  // An empty guess is recorded as "???" by the server.
  useImperativeHandle(ref, () => ({ submitNow: () => onSubmit(guess.trim()) }), [guess, onSubmit]);

  const handleSubmit = () => {
    if (guess.trim()) {
      onSubmit(guess.trim());
    }
  };

  return (
    <div className="guess-area">
      <div className="prompt-card prompt-card--guess">
        <span className="eyebrow">Your turn to guess</span>
        <strong className="prompt-word">What is this?</strong>
      </div>

      <div className="gallery-frame">
        {drawingDataUrl ? (
          <img src={drawingDataUrl} alt="The drawing to guess" className="guess-image" />
        ) : (
          <div className="guess-blank">
            <span className="guess-blank-mark" aria-hidden="true">?</span>
            They didn’t draw anything! Have a wild guess.
          </div>
        )}
      </div>

      <form
        className="guess-form"
        onSubmit={e => { e.preventDefault(); handleSubmit(); }}
      >
        <label className="sr-only" htmlFor="guess">Your guess</label>
        <input
          id="guess"
          type="text"
          placeholder="I think it’s…"
          value={guess}
          onChange={e => setGuess(e.target.value)}
          maxLength={100}
          autoFocus
          autoComplete="off"
        />
        <button
          type="submit"
          className="btn btn-primary"
          disabled={!guess.trim()}
        >
          <CheckIcon /> Lock it in
        </button>
      </form>
    </div>
  );
});
