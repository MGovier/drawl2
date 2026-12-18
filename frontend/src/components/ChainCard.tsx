import type { CSSProperties } from 'react';
import { Chain, Player, TURN_DRAW } from '../lib/protocol';
import { avatarForPlayer } from '../lib/avatars';
import { Avatar } from './Avatar';
import { StarIcon, ThumbIcon } from './Icons';

interface Props {
  chain: Chain;
  chainIndex: number;
  players: Player[];
  voteMode?: boolean;
  voted?: boolean;
  onVoteSuccess?: () => void;
  favouriteMode?: boolean;
  favouriteKey?: string;
  onFavourite?: (entryKey: string) => void;
  /** The drawing everyone voted their favourite, once voting is over. */
  winnerKey?: string;
}

export function ChainCard({
  chain, chainIndex, players, voteMode, voted, onVoteSuccess,
  favouriteMode, favouriteKey, onFavourite, winnerKey,
}: Props) {
  const getPlayerName = (id: string) => players.find(p => p.id === id)?.name || 'Someone who left';
  const owner = getPlayerName(chain.ownerId);
  const ownerAvatar = avatarForPlayer(players, chain.ownerId);
  const titleId = `chain-${chainIndex}-title`;

  return (
    <article
      className={`chain-card panel${voted ? ' chain-card--voted' : ''}`}
      style={{ '--accent': ownerAvatar.color } as CSSProperties}
      aria-labelledby={titleId}
    >
      <header className="chain-header">
        <Avatar avatar={ownerAvatar.key} size={56} motion="idle" delay={chainIndex * 0.6} />
        <div className="chain-title">
          <h3 id={titleId}>{owner}’s chain</h3>
          <p className="chain-word">
            Started as <strong>{chain.originalWord}</strong>
          </p>
        </div>
        {voteMode && (
          <button
            className={`vote-btn${voted ? ' vote-btn--on' : ''}`}
            onClick={onVoteSuccess}
            aria-pressed={!!voted}
            title="Did the word survive the chain?"
          >
            <ThumbIcon size={20} /> It survived!
          </button>
        )}
      </header>

      {voted && <span className="survived-stamp" aria-hidden="true">Survived!</span>}

      <ol className="chain-entries">
        {chain.entries.map((entry, i) => {
          const entryKey = `${chainIndex}:${i}`;
          const isDrawing = entry.type === TURN_DRAW;
          const isFavSelected = favouriteKey === entryKey;
          const isWinner = winnerKey === entryKey;
          const name = getPlayerName(entry.playerId);
          const a = avatarForPlayer(players, entry.playerId);

          return (
            <li
              key={i}
              className={`chain-entry chain-entry--${isDrawing ? 'drawing' : 'guess'}`}
              style={{ '--i': i, '--accent': a.color } as CSSProperties}
            >
              <div className="chain-entry-who">
                <Avatar avatar={a.key} size={40} motion="still" />
                <span className="chain-player">
                  {name} <span className="muted">{isDrawing ? 'drew' : 'guessed'}</span>
                </span>
              </div>

              {isDrawing ? (
                <div className={`chain-drawing-wrap${isFavSelected ? ' is-fav' : ''}${isWinner ? ' is-winner' : ''}`}>
                  {entry.drawing ? (
                    <img src={entry.drawing} alt={`${name}’s drawing`} className="chain-drawing" />
                  ) : (
                    <div className="chain-blank">Nothing drawn!</div>
                  )}
                  {isWinner && <span className="winner-ribbon">★ Crowd favourite</span>}
                  {favouriteMode && entry.drawing && onFavourite && (
                    <button
                      className={`fav-btn${isFavSelected ? ' fav-btn--on' : ''}`}
                      onClick={() => onFavourite(entryKey)}
                      aria-pressed={isFavSelected}
                      aria-label={`Favourite drawing: ${name}’s`}
                      title="Pick as your favourite drawing"
                    >
                      <StarIcon filled={isFavSelected} size={24} />
                      {isFavSelected && <span className="fav-burst" aria-hidden="true" />}
                    </button>
                  )}
                </div>
              ) : (
                <p className="speech-bubble">{entry.guess || '???'}</p>
              )}
            </li>
          );
        })}
      </ol>
    </article>
  );
}
