import { useRef, useState, useCallback, useEffect, useImperativeHandle, forwardRef, type CSSProperties } from 'react';
import { Stroke, Point, redrawCanvas, drawStroke } from '../lib/canvas';
import { CheckIcon, EraserIcon, TrashIcon, UndoIcon } from './Icons';

const COLORS = [
  { value: '#1d1d1f', name: 'Black' },
  { value: '#8d8d8d', name: 'Grey' },
  { value: '#e5383b', name: 'Red' },
  { value: '#f48c06', name: 'Orange' },
  { value: '#ffd23f', name: 'Yellow' },
  { value: '#38a83c', name: 'Green' },
  { value: '#2f6fe0', name: 'Blue' },
  { value: '#8a4fd8', name: 'Purple' },
  { value: '#ff70a6', name: 'Pink' },
  { value: '#8a5428', name: 'Brown' },
];
const SIZES = [
  { value: 3, name: 'Fine' },
  { value: 6, name: 'Medium' },
  { value: 12, name: 'Thick' },
  { value: 20, name: 'Chunky' },
];
const CANVAS_W = 600;
const CANVAS_H = 600;

export interface DrawingCanvasHandle {
  /** Sends whatever is on the canvas, e.g. when time runs out. */
  submitNow: () => void;
}

interface Props {
  prompt: string;
  onSubmit: (dataUrl: string) => void;
}

export const DrawingCanvas = forwardRef<DrawingCanvasHandle, Props>(function DrawingCanvas({ prompt, onSubmit }, ref) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [strokes, setStrokes] = useState<Stroke[]>([]);
  const [currentStroke, setCurrentStroke] = useState<Point[]>([]);
  const [color, setColor] = useState(COLORS[0].value);
  const [brushSize, setBrushSize] = useState(6);
  const [isEraser, setIsEraser] = useState(false);
  const drawingRef = useRef(false);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d')!;
    redrawCanvas(ctx, strokes, CANVAS_W, CANVAS_H);
  }, [strokes]);

  const getPoint = useCallback((e: React.PointerEvent): Point => {
    const canvas = canvasRef.current!;
    const rect = canvas.getBoundingClientRect();
    return {
      x: ((e.clientX - rect.left) / rect.width) * CANVAS_W,
      y: ((e.clientY - rect.top) / rect.height) * CANVAS_H,
    };
  }, []);

  const handlePointerDown = useCallback((e: React.PointerEvent) => {
    e.preventDefault();
    (e.target as HTMLElement).setPointerCapture(e.pointerId);
    drawingRef.current = true;
    setCurrentStroke([getPoint(e)]);
  }, [getPoint]);

  const handlePointerMove = useCallback((e: React.PointerEvent) => {
    if (!drawingRef.current) return;
    e.preventDefault();
    const pt = getPoint(e);
    setCurrentStroke(prev => {
      const next = [...prev, pt];
      // Live preview
      const canvas = canvasRef.current;
      if (canvas) {
        const ctx = canvas.getContext('2d')!;
        drawStroke(ctx, {
          points: next,
          color: isEraser ? '#ffffff' : color,
          width: isEraser ? 20 : brushSize,
        });
      }
      return next;
    });
  }, [getPoint, color, brushSize, isEraser]);

  const handlePointerUp = useCallback(() => {
    if (!drawingRef.current) return;
    drawingRef.current = false;
    setCurrentStroke(prev => {
      if (prev.length > 0) {
        const stroke: Stroke = {
          points: prev,
          color: isEraser ? '#ffffff' : color,
          width: isEraser ? 20 : brushSize,
        };
        setStrokes(s => [...s, stroke]);
      }
      return [];
    });
  }, [color, brushSize, isEraser]);

  const handleUndo = () => {
    setStrokes(s => s.slice(0, -1));
  };

  // Ctrl/Cmd+Z undoes the last stroke.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && !e.shiftKey && e.key.toLowerCase() === 'z') {
        e.preventDefault();
        setStrokes(s => s.slice(0, -1));
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const handleClear = () => {
    setStrokes([]);
  };

  const handleSubmit = useCallback(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    onSubmit(canvas.toDataURL('image/png'));
  }, [onSubmit]);

  // Out of time: send what's there, including a stroke still being drawn
  // (its live preview is already on the canvas). An untouched canvas goes as
  // an empty drawing, which the guesser sees as "didn't draw anything".
  const hasInk = strokes.length > 0 || currentStroke.length > 0;
  useImperativeHandle(ref, () => ({
    submitNow: () => (hasInk ? handleSubmit() : onSubmit('')),
  }), [hasInk, handleSubmit, onSubmit]);

  const colorName = COLORS.find(c => c.value === color)?.name ?? '';

  return (
    <div className="drawing-area">
      <div className="prompt-card" key={prompt}>
        <span className="eyebrow">Your word to draw</span>
        <strong className="prompt-word">{prompt}</strong>
      </div>

      <div className="easel-frame">
          <canvas
            ref={canvasRef}
            width={CANVAS_W}
            height={CANVAS_H}
            className="drawing-canvas"
            onPointerDown={handlePointerDown}
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
            onPointerLeave={handlePointerUp}
            style={{ touchAction: 'none' }}
            role="img"
            aria-label={`Drawing canvas for "${prompt}". ${isEraser ? 'Eraser' : `${colorName} paint`} selected.`}
          />
      </div>

        <div className="toolbar" role="toolbar" aria-label="Drawing tools">
          <div className="palette" role="group" aria-label="Paint colour">
            {COLORS.map(c => (
              <button
                key={c.value}
                className="paint-blob"
                style={{ '--paint': c.value } as CSSProperties}
                aria-label={c.name}
                aria-pressed={c.value === color && !isEraser}
                title={c.name}
                onClick={() => { setColor(c.value); setIsEraser(false); }}
              />
            ))}
          </div>

          <div className="tool-row">
            <div className="size-picker" role="group" aria-label="Brush size">
              {SIZES.map(sz => (
                <button
                  key={sz.value}
                  className="size-btn"
                  aria-label={`${sz.name} brush`}
                  aria-pressed={sz.value === brushSize && !isEraser}
                  title={`${sz.name} brush`}
                  onClick={() => { setBrushSize(sz.value); setIsEraser(false); }}
                >
                  <span
                    className="size-dot"
                    style={{ width: sz.value + 4, height: sz.value + 4, background: isEraser ? undefined : color }}
                  />
                </button>
              ))}
            </div>
            <div className="tool-buttons">
              <button
                className="tool-btn"
                aria-pressed={isEraser}
                onClick={() => setIsEraser(!isEraser)}
              >
                <EraserIcon /> Eraser
              </button>
              <button className="tool-btn" onClick={handleUndo} disabled={strokes.length === 0} aria-keyshortcuts="Control+Z">
                <UndoIcon /> Undo
              </button>
              <button className="tool-btn" onClick={handleClear} disabled={strokes.length === 0}>
                <TrashIcon /> Clear
              </button>
            </div>
          </div>
        </div>

      <button className="btn btn-primary btn-big btn-submit" onClick={handleSubmit}>
        <CheckIcon /> Done!
      </button>
    </div>
  );
});
