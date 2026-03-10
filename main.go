package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/xmr402/ripley-guard-go/guard" // Assume initialized module
)

func main() {
	options := guard.RipleyGuardOptions{
		NodeRpcUrl:     "http://127.0.0.1:18081",
		WalletAddress:  "888tNkbaB65ad3hgE9R916PP56bdz1c9v...",
		AmountPiconero: 1000,
		ServerSecret:   "go-tactical-v2",
		ExpireWindow:   5 * time.Minute,
	}

	mux := http.NewServeMux()

	// 1. HTTP 402 Gating
	protectedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message": "Access Granted! XMR402 Go v2.0 verified."}`)
	})

	mux.Handle("/protected", guard.GuardMiddleware(options)(protectedHandler))

	// 2. WebSocket Relay Stub (Implementation left to user with gorilla/websocket)
	mux.HandleFunc("/relay", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "XMR402 WebSocket Relay (v2.0) is active. Please use a WS client.")
	})

	fmt.Println("XMR402 Guard (Go v2.0) - Listening on :8080")
	http.ListenAndServe(":8080", mux)
}
