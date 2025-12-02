import React, { useState } from 'react';
import {
  View,
  StyleSheet,
  Text,
  TouchableOpacity,
  TextInput,
  Dimensions,
} from 'react-native';
import { RTCView } from 'react-native-webrtc';
import { GestureDetector, Gesture } from 'react-native-gesture-handler';
import { useWebRTC } from '../hooks/useWebRTC';
import { useWebSocket } from '../hooks/useWebSocket';

const { width, height } = Dimensions.get('window');

export const RemoteScreen = () => {
  const [serverUrl, setServerUrl] = useState('http://192.168.1.100:8080');
  const { remoteStream, isConnected: webrtcConnected, connect, disconnect } = useWebRTC({ serverUrl });
  const { isConnected: wsConnected, sendEvent } = useWebSocket({ serverUrl });

  // タップジェスチャー
  const tap = Gesture.Tap().onEnd((event) => {
    const relativeX = event.x / width;
    const relativeY = event.y / height;

    sendEvent({
      type: 'click',
      x: relativeX,
      y: relativeY,
      button: 'left',
    });
  });

  // 長押しジェスチャー（右クリック）
  const longPress = Gesture.LongPress()
    .minDuration(500)
    .onEnd((event) => {
      const relativeX = event.x / width;
      const relativeY = event.y / height;

      sendEvent({
        type: 'click',
        x: relativeX,
        y: relativeY,
        button: 'right',
      });
    });

  // パンジェスチャー（ドラッグ）
  const pan = Gesture.Pan().onUpdate((event) => {
    const relativeX = event.x / width;
    const relativeY = event.y / height;

    sendEvent({
      type: 'move',
      x: relativeX,
      y: relativeY,
    });
  });

  const composed = Gesture.Exclusive(longPress, tap, pan);

  return (
    <View style={styles.container}>
      {!webrtcConnected ? (
        <View style={styles.setupContainer}>
          <Text style={styles.title}>Remote Desktop</Text>
          <TextInput
            style={styles.input}
            placeholder="Server URL (e.g., http://192.168.1.100:8080)"
            value={serverUrl}
            onChangeText={setServerUrl}
            autoCapitalize="none"
            autoCorrect={false}
          />
          <TouchableOpacity style={styles.button} onPress={connect}>
            <Text style={styles.buttonText}>Connect</Text>
          </TouchableOpacity>
          <View style={styles.statusContainer}>
            <Text style={styles.statusText}>
              WebSocket: {wsConnected ? '✅ Connected' : '❌ Disconnected'}
            </Text>
          </View>
        </View>
      ) : (
        <View style={styles.videoContainer}>
          <GestureDetector gesture={composed}>
            <View style={styles.gestureArea}>
              {remoteStream && (
                <RTCView
                  streamURL={remoteStream.toURL()}
                  style={styles.video}
                  objectFit="contain"
                />
              )}
            </View>
          </GestureDetector>
          <TouchableOpacity style={styles.disconnectButton} onPress={disconnect}>
            <Text style={styles.buttonText}>Disconnect</Text>
          </TouchableOpacity>
        </View>
      )}
    </View>
  );
};

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#000',
  },
  setupContainer: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
    padding: 20,
  },
  title: {
    fontSize: 24,
    fontWeight: 'bold',
    color: '#fff',
    marginBottom: 30,
  },
  input: {
    width: '100%',
    backgroundColor: '#fff',
    padding: 15,
    borderRadius: 8,
    marginBottom: 20,
    fontSize: 16,
  },
  button: {
    backgroundColor: '#007AFF',
    paddingVertical: 15,
    paddingHorizontal: 40,
    borderRadius: 8,
  },
  buttonText: {
    color: '#fff',
    fontSize: 16,
    fontWeight: 'bold',
  },
  statusContainer: {
    marginTop: 20,
  },
  statusText: {
    color: '#fff',
    fontSize: 14,
  },
  videoContainer: {
    flex: 1,
  },
  gestureArea: {
    flex: 1,
  },
  video: {
    flex: 1,
    backgroundColor: '#000',
  },
  disconnectButton: {
    position: 'absolute',
    top: 40,
    right: 20,
    backgroundColor: '#FF3B30',
    paddingVertical: 10,
    paddingHorizontal: 20,
    borderRadius: 8,
  },
});
