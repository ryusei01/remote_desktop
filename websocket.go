package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 本番環境では適切なオリジンチェックを実装
	},
}

// InputEvent はスマホから送られてくる入力イベント
type InputEvent struct {
	Type string  `json:"type"` // "click", "drag", "scroll", "key"
	X    float64 `json:"x"`    // 相対座標 0.0-1.0
	Y    float64 `json:"y"`    // 相対座標 0.0-1.0
	// クリック用
	Button string `json:"button"` // "left", "right", "middle"
	// スクロール用
	DeltaX float64 `json:"deltaX"`
	DeltaY float64 `json:"deltaY"`
	// キーボード用
	Key     string `json:"key"`
	KeyCode int    `json:"keyCode"`
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	log.Println("📱 New WebSocket connection established")

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			break
		}

		var event InputEvent
		if err := json.Unmarshal(message, &event); err != nil {
			log.Printf("Failed to parse input event: %v", err)
			continue
		}

		// 入力イベントを処理
		handleInputEvent(event)
	}

	log.Println("📱 WebSocket connection closed")
}
