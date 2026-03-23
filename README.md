# Go Real-Time Stock Ticker 📈

A high-performance, concurrent WebSocket server built in Go that pushes live, simulated financial data to a vanilla JavaScript frontend in real-time. 

This project demonstrates the shift from traditional REST API "Client-Pull" architecture to a persistent "Server-Push" model, enabling zero-latency data streaming for dynamic interfaces.

## Features
* **Live Data Streaming:** Establishes a persistent bi-directional WebSocket connection to stream data points instantly without HTTP overhead or page reloads.
* **Go Concurrency:** Utilizes Go's `time.Ticker` and lightweight Goroutines to manage continuous, non-blocking background tasks.
* **Vanilla Frontend:** A clean, zero-dependency HTML/JS client that dynamically updates the DOM based on incoming JSON payloads.
* **Volatility Simulation:** Implements a randomized mathematical algorithm to simulate realistic, fluctuating stock market behavior.

## Tech Stack
* **Backend:** Go (Golang)
* **WebSocket Protocol:** `gorilla/websocket`
* **Frontend:** Vanilla JavaScript (ES6+), HTML5, CSS3

## Prerequisites
* [Go](https://go.dev/dl/) installed on your machine.

## Installation & Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/ssteve221/stock-ticker.git
   ```
   ```bash
   cd stock-ticker
   ```

2. Install the Gorilla WebSocket package:
```bash
go get github.com/gorilla/websocket
```
(Note: If you experience a TLS timeout depending on your OS/Network configuration, run GOSUMDB=off go get github.com/gorilla/websocket)

3. Start the Go server:

```bash
go run main.go
```

Usage:

Unlike a standard REST API, this WebSocket server pushes data to a connected client.

To view the live ticker:

Ensure the Go server is running in your terminal.

Open the index.html file directly in any modern web browser.

Watch the terminal for the ✅ Client connected! log, and watch the browser UI instantly begin rendering live price updates.

Architecture & What I Learned:

Building this project solidified my understanding of persistent network connections versus stateless HTTP requests. By utilizing the gorilla/websocket package and Go's built-in concurrency model, I learned how to safely manage open connections, push JSON data aggressively from the server side, and handle instant UI state changes on the frontend using event listeners.
