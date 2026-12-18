import { Avatar } from './Avatar';
import { HomeIcon } from './Icons';

interface Props {
  message: string;
  onRestart: () => void;
}

export function AIError({ message, onRestart }: Props) {
  return (
    <main className="screen ai-error">
      <div className="ai-error-scene" aria-hidden="true">
        <span className="smoke smoke--1" />
        <span className="smoke smoke--2" />
        <span className="smoke smoke--3" />
        <Avatar avatar="steel" size={160} motion="dizzy" />
      </div>
      <section className="panel panel--taped ai-error-card" role="alert">
        <h1 className="ai-error-title">A robot short-circuited</h1>
        <p className="ai-error-message">{message}</p>
        <button className="btn btn-primary btn-big" onClick={onRestart}>
          <HomeIcon /> Back to home
        </button>
      </section>
    </main>
  );
}
