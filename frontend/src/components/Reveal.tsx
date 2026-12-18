import { useState } from 'react';
import { Chain, Player } from '../lib/protocol';
import { ChainCard } from './ChainCard';
import { Scoreboard } from './Scoreboard';
import { Confetti, Dots } from './Decor';
import { HomeIcon, PlayIcon } from './Icons';

interface Props {
  chains: Chain[];
  players: Player[];
  scores: Record<string, number>;
  playerId: string;
  hostId: string;
  favDrawing: string;
  votingDone: boolean;
  waiting: boolean;
  onSubmitVotes: (successChains: number[], favDrawing: string) => void;
  onPlayAgain: () => void;
  onHome: () => void;
}

export function Reveal({ chains, players, scores, playerId, hostId, favDrawing, votingDone, waiting, onSubmitVotes, onPlayAgain, onHome }: Props) {
  const [selectedChains, setSelectedChains] = useState<Set<number>>(new Set());
  const [selectedFav, setSelectedFav] = useState('');
  const [submitted, setSubmitted] = useState(false);
  const isHost = playerId === hostId;
  const isWaiting = submitted || waiting;
  const voting = !isWaiting && !votingDone;
  const hostName = players.find(p => p.id === hostId)?.name || 'the host';

  const toggleChain = (idx: number) => {
    setSelectedChains(prev => {
      const next = new Set(prev);
      if (next.has(idx)) next.delete(idx);
      else next.add(idx);
      return next;
    });
  };

  const handleSubmit = () => {
    setSubmitted(true);
    onSubmitVotes(Array.from(selectedChains), selectedFav);
  };

  return (
    <main className="screen reveal">
      <Confetti key={votingDone ? 'results' : 'gallery'} pieces={votingDone ? 70 : 44} />

      <header className="reveal-header">
        <h1 className="screen-title">{votingDone ? 'The results are in!' : 'The gallery'}</h1>
        <p className="reveal-subtitle" role="status">
          {votingDone
            ? 'Here’s how everyone did.'
            : isWaiting
              ? <>Votes in! Waiting for everyone else<Dots /></>
              : <>Give a <strong>thumbs up</strong> to every chain where the word survived, and a <strong>star</strong> to your favourite drawing.</>}
        </p>
      </header>

      <div className="review-layout">
        <div className="review-chains">
          {chains.map((chain, i) => (
            <ChainCard
              key={i}
              chain={chain}
              chainIndex={i}
              players={players}
              voteMode={voting}
              voted={selectedChains.has(i)}
              onVoteSuccess={() => toggleChain(i)}
              favouriteMode={voting}
              favouriteKey={selectedFav}
              onFavourite={key => setSelectedFav(prev => (prev === key ? '' : key))}
              winnerKey={votingDone ? favDrawing : undefined}
            />
          ))}
        </div>

        <div className="review-side">
          <Scoreboard players={players} scores={scores} playerId={playerId} />

          <div className="reveal-actions panel">
            {isHost ? (
              <button className="btn btn-primary btn-block" onClick={onPlayAgain}>
                <PlayIcon /> Play again
              </button>
            ) : (
              <p className="muted reveal-waiting">{hostName} can start another round<Dots /></p>
            )}
            <button className="btn btn-secondary btn-block" onClick={onHome}>
              <HomeIcon /> Leave game
            </button>
          </div>
        </div>
      </div>

      {voting && (
        <div className="vote-bar">
          <p className="vote-bar-summary" aria-live="polite">
            <span><strong>{selectedChains.size}</strong> {selectedChains.size === 1 ? 'chain' : 'chains'} survived</span>
            <span aria-hidden="true">·</span>
            <span>{selectedFav ? 'Favourite picked ★' : 'No favourite yet'}</span>
          </p>
          <button className="btn btn-primary" onClick={handleSubmit}>
            Submit votes
          </button>
        </div>
      )}
    </main>
  );
}
