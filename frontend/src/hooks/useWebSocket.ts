import { useRef, useCallback, useEffect } from 'react';
import { ServerMessage } from '../lib/protocol';

// onClose runs when the current connection closes without us asking it to:
// the server refused or dropped it. It doesn't run after disconnect(), or for
// a connection replaced by a newer connect().
export function useWebSocket(onMessage: (msg: ServerMessage) => void, onClose?: () => void) {
  const wsRef = useRef<WebSocket | null>(null);
  const onMessageRef = useRef(onMessage);
  onMessageRef.current = onMessage;
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;

  const connect = useCallback((token: string, gameCode: string) => {
    const old = wsRef.current;
    wsRef.current = null;
    old?.close();
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.host;
    const params = new URLSearchParams({ token, game: gameCode });
    const ws = new WebSocket(`${protocol}//${host}/ws?${params}`);

    ws.onmessage = (e) => {
      const msg = JSON.parse(e.data) as ServerMessage;
      onMessageRef.current(msg);
    };

    ws.onclose = () => {
      if (wsRef.current !== ws) return;
      wsRef.current = null;
      onCloseRef.current?.();
    };

    wsRef.current = ws;
  }, []);

  const send = useCallback((type: string, data?: any) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type, data: data || {} }));
    }
  }, []);

  const disconnect = useCallback(() => {
    const ws = wsRef.current;
    wsRef.current = null;
    ws?.close();
  }, []);

  useEffect(() => disconnect, [disconnect]);

  return { connect, send, disconnect };
}
