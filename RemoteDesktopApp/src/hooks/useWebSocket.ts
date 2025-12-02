import { useEffect, useRef, useState } from 'react';

interface InputEvent {
  type: 'click' | 'move' | 'drag' | 'scroll' | 'key';
  x?: number;
  y?: number;
  button?: 'left' | 'right' | 'middle';
  deltaX?: number;
  deltaY?: number;
  key?: string;
}

interface UseWebSocketProps {
  serverUrl: string;
}

export const useWebSocket = ({ serverUrl }: UseWebSocketProps) => {
  const [isConnected, setIsConnected] = useState(false);
  const ws = useRef<WebSocket | null>(null);

  useEffect(() => {
    const wsUrl = serverUrl.replace('http://', 'ws://').replace('https://', 'wss://');
    const socket = new WebSocket(`${wsUrl}/ws`);

    socket.onopen = () => {
      console.log('WebSocket connected');
      setIsConnected(true);
    };

    socket.onclose = () => {
      console.log('WebSocket disconnected');
      setIsConnected(false);
    };

    socket.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    ws.current = socket;

    return () => {
      socket.close();
    };
  }, [serverUrl]);

  const sendEvent = (event: InputEvent) => {
    if (ws.current && ws.current.readyState === WebSocket.OPEN) {
      ws.current.send(JSON.stringify(event));
    }
  };

  return {
    isConnected,
    sendEvent,
  };
};
