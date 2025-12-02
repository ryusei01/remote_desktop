import { useEffect, useRef, useState } from 'react';
import { MediaStream } from 'react-native-webrtc';

interface UseWebRTCProps {
  serverUrl: string;
}

export const useWebRTC = ({ serverUrl }: UseWebRTCProps) => {
  const [remoteStream, setRemoteStream] = useState<MediaStream | null>(null);
  const [isConnected, setIsConnected] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const peerConnection = useRef<RTCPeerConnection | null>(null);

  const connect = async () => {
    try {
      // RTCPeerConnection作成
      const configuration = {
        iceServers: [{ urls: 'stun:stun.l.google.com:19302' }],
      };

      const pc = new RTCPeerConnection(configuration);
      peerConnection.current = pc;

      // リモートストリーム受信
      pc.ontrack = (event) => {
        if (event.streams && event.streams[0]) {
          setRemoteStream(event.streams[0]);
          setIsConnected(true);
        }
      };

      // ICE候補
      pc.onicecandidate = (event) => {
        if (event.candidate) {
          console.log('ICE candidate:', event.candidate);
        }
      };

      // Offer作成
      const offer = await pc.createOffer({
        offerToReceiveVideo: true,
        offerToReceiveAudio: false,
      });

      await pc.setLocalDescription(offer);

      // サーバーにOfferを送信
      const response = await fetch(`${serverUrl}/webrtc/offer`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(offer),
      });

      const answer = await response.json();
      await pc.setRemoteDescription(answer);

      console.log('WebRTC connection established');
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Unknown error';
      setError(errorMessage);
      console.error('WebRTC connection error:', err);
    }
  };

  const disconnect = () => {
    if (peerConnection.current) {
      peerConnection.current.close();
      peerConnection.current = null;
    }
    setRemoteStream(null);
    setIsConnected(false);
  };

  useEffect(() => {
    return () => {
      disconnect();
    };
  }, []);

  return {
    remoteStream,
    isConnected,
    error,
    connect,
    disconnect,
  };
};
