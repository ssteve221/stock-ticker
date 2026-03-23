package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// 1. Configure the WebSocket Upgrader
var upgrader = websocket.Upgrader{

	CheckOrigin: func(r *http.Request) bool { return true },
}

// 2. Define the JSON structure to push to the client
type StockData struct {
	Symbol string  `json:"symbol"`
	Price  float64 `json:"price"`
}

// 3. The WebSocket Handler
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Upgrade the standard HTTP request to a persistent WebSocket connection
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("❌ Upgrade error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("✅ Client connected!")

	// Create a ticker that fires exactly once every second
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	// Starting fake price
	currentPrice := 150.00

	// 4. The Infinite Loop (Server Push)
	for {
		// This blocks until the ticker ticks (1 second)
		<-ticker.C

		// Simulate market volatility (random number between -1.0 and +1.0)
		change := (rand.Float64() * 2) - 1
		currentPrice += change

		data := StockData{
			Symbol: "TECH",
			Price:  currentPrice,
		}

		// Push the JSON payload directly to the connected client
		err := conn.WriteJSON(data)
		if err != nil {
			fmt.Println("🔌 Client disconnected")
			break // Break the loop and close the connection if the user closes their browser
		}
	}
}

func main() {
	http.HandleFunc("/ws", handleWebSocket)

	fmt.Println("🚀 WebSocket server running on ws://localhost:8080/ws")
	// Start the server
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}
