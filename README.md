# Ripley Guard (Go)

Industrial-grade Monero payment gating for modern APIs. IETF-compliant, 0-conf enabled, and built for the sovereign internet.

## Overview

`ripley-guard-go` is a high-performance HTTP middleware for Go's standard library and compatible frameworks (like Chi, Gin, or Echo). It implements the **XMR402 Protocol**, allowing you to monetize API resources with absolute privacy.

## Features

- **Instruction Binding**: Pay-per-instruction security via HMAC-SHA256 payload binding.
- **XMR402 Standard**: Native implementation of the IETF-compliant HTTP 402 flow with `timestamp`.
- **0-Conf Verification**: Instant resource unlocking via Monero transaction proofs.
- **Stateless Nonces**: Cryptographically secure, time-windowed nonces.

## Installation

```bash
go get github.com/KYC-rip/ripley-guard-go
```

## Quick Start (Standard Library)

```go
package main

import (
	"fmt"
	"net/http"
	"github.com/KYC-rip/ripley-guard-go/guard"
)

func main() {
	options := guard.RipleyGuardOptions{
		NodeRpcUrl:     "http://127.0.0.1:18081/json_rpc",
		WalletAddress:  "888tNkbaB65ad3hgE9R916PP56bdz1c9v...",
		AmountPiconero: 1000000,
		ServerSecret:   "your-tactical-secret",
	}

	mux := http.NewServeMux()
	
	// Wrap your protected handler with GuardMiddleware
	protectedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"message": "Sovereign Content Unlocked"}`)
	})

	mux.Handle("/api/resource", guard.Middleware(options, protectedHandler))

	http.ListenAndServe(":8080", mux)
}
```

## Protocol

For a detailed protocol specification, visit [XMR402.org](https://xmr402.org).

## License

MIT © [KYC.rip](https://kyc.rip)
