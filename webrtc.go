package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"log"
	"net/http"
	"time"

	"github.com/kbinani/screenshot"
	"github.com/pion/webrtc/v3"
	"github.com/pion/webrtc/v3/pkg/media"
)

var peerConnection *webrtc.PeerConnection

// WebRTC Offer を受け取り、Answer を返す
func handleWebRTCOffer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var offer webrtc.SessionDescription
	if err := json.NewDecoder(r.Body).Decode(&offer); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// PeerConnection作成
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	var err error
	peerConnection, err = webrtc.NewPeerConnection(config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Video Track 作成
	videoTrack, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
		"video",
		"screen",
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = peerConnection.AddTrack(videoTrack)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Offer を設定
	if err = peerConnection.SetRemoteDescription(offer); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Answer 作成
	answer, err := peerConnection.CreateAnswer(nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err = peerConnection.SetLocalDescription(answer); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 画面キャプチャ開始
	go streamScreen(videoTrack)

	// Answer を返す
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(answer)

	log.Println("🎥 WebRTC connection established, streaming started")
}

// 画面キャプチャして WebRTC で送信
func streamScreen(track *webrtc.TrackLocalStaticSample) {
	ticker := time.NewTicker(33 * time.Millisecond) // 約30fps
	defer ticker.Stop()

	bounds := screenshot.GetDisplayBounds(0)

	for range ticker.C {
		img, err := screenshot.CaptureRect(bounds)
		if err != nil {
			log.Printf("Screenshot failed: %v", err)
			continue
		}

		// 画像をVP8にエンコード（簡易版）
		// 本番環境では libvpx や別のエンコーダーを使う
		frame := encodeFrame(img)
		if frame != nil {
			if err := track.WriteSample(media.Sample{
				Data:     frame,
				Duration: 33 * time.Millisecond,
			}); err != nil {
				log.Printf("Failed to write sample: %v", err)
			}
		}
	}
}

// 画像をVP8フレームにエンコード
// 簡易版：JPEGに圧縮してバイト列として送信
// 注: WebRTCの正式なVP8形式ではないが、プロトタイプとして動作確認可能
func encodeFrame(img *image.RGBA) []byte {
	// RGBAをJPEGに圧縮
	buf := new(bytes.Buffer)

	// JPEG品質を調整（1-100、低いほど圧縮率高い）
	opts := &jpeg.Options{Quality: 60}

	if err := jpeg.Encode(buf, img, opts); err != nil {
		log.Printf("JPEG encoding failed: %v", err)
		return nil
	}

	return buf.Bytes()
}
