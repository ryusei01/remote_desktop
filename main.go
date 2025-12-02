package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// シグナルハンドリング
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// HTTPサーバー起動
	http.HandleFunc("/ws", handleWebSocket)
	http.HandleFunc("/webrtc/offer", handleWebRTCOffer)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := ":8080"
	fmt.Printf("🚀 Remote Desktop Server starting on http://localhost%s\n", port)
	fmt.Println("📺 WebSocket endpoint: ws://localhost:8080/ws")
	fmt.Println("🎥 WebRTC endpoint: http://localhost:8080/webrtc/offer")

	go func() {
		if err := http.ListenAndServe(port, nil); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 終了シグナル待機
	<-sigChan
	fmt.Println("\n👋 Shutting down server...")
}
