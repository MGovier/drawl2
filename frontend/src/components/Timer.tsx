import { useEffect, useState } from 'react';

interface Props {
  remaining: number;
  total: number;
}

/** Time left in the turn, as a draining paint tube. */
export function Timer({ remaining, total }: Props) {
  const pct = Math.max(0, Math.min(100, (remaining / Math.max(total, 1)) * 100));
  const level = remaining <= 10 ? 'urgent' : pct <= 50 ? 'warn' : 'ok';

  // Tell screen reader users once when time is nearly up, rather than every tick.
  const [announce, setAnnounce] = useState('');
  useEffect(() => {
    if (remaining === 10) setAnnounce('10 seconds left');
    else if (remaining > 10) setAnnounce('');
  }, [remaining]);

  return (
    <div className={`timer timer--${level}`}>
      <div
        className="timer-bar"
        role="progressbar"
        aria-label="Time left"
        aria-valuemin={0}
        aria-valuemax={total}
        aria-valuenow={remaining}
        aria-valuetext={`${remaining} seconds left`}
      >
        <div className="timer-fill" style={{ width: `${pct}%` }} />
      </div>
      <span className="timer-text" aria-hidden="true" key={level === 'urgent' ? remaining : 'calm'}>
        {remaining}
      </span>
      <span className="sr-only" aria-live="assertive">{announce}</span>
    </div>
  );
}
