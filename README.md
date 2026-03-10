# 🛡️ Ripley Guard (Go)

> **XMR402 v2.0**: Lightweight, stateless Monero payment gating for the Go ecosystem.

The Go implementation of the XMR402 v2.0 protocol, designed for high-concurrency agents and microservices.

## ⚡ Features

* **Decoupled Architecture**: `core`, `http`, and `ws` logic split for transport agnosticism.
* **Standard Library Friendly**: Built on top of `net/http` for zero-dependency core logic.
* **Payload Binding**: Cryptographically binds challenges to request metadata.
* **Rolling Time Windows**: Stateless nonce validation with a configurable grace period.

## 🚀 Usage

### HTTP Middleware

```go
import "github.com/xmr402/ripley-guard-go/guard"

mux.Handle("/protected", guard.GuardMiddleware(options)(protectedHandler))
```

### WebSocket Relay (P2P)

```go
import "github.com/xmr402/ripley-guard-go/guard"

// Use guard.CreateChallengeFrame and guard.VerifyProofFrame 
// inside your WebSocket handler.
```

## ⚙️ Configuration

```go
options := guard.RipleyGuardOptions{
    NodeRpcUrl:     "http://127.0.0.1:18081",
    WalletAddress:  "888t...",
    AmountPiconero: 1000,
    ServerSecret:   "go-tactical-v2",
    ExpireWindow:   5 * time.Minute,
}
```

## License

MIT © [XBToshi](https://x.com/xbtoshi) / [KYC.rip](https://kyc.rip)
