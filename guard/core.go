package guard

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RipleyGuardOptions defines v2.0 configuration
type RipleyGuardOptions struct {
	NodeRpcUrl     string
	WalletAddress  string
	AmountPiconero uint64
	ServerSecret   string
	ExpireWindow   time.Duration
}

// NonceContext carries stateless binding data
type NonceContext struct {
	ClientIp    string
	Url         string
	PayloadHash string
	Window      int64
}

// GenerateNonce creates an intent-bound SHA-256 nonce (truncated to 16 chars)
func GenerateNonce(secret string, ctx NonceContext) string {
	rawData := fmt.Sprintf("%s:%s:%s:%d:%s", ctx.ClientIp, ctx.PayloadHash, ctx.Url, ctx.Window, secret)
	hash := sha256.Sum256([]byte(rawData))
	return fmt.Sprintf("%x", hash)[:16]
}

// VerifyPayment checks TX proof against RPC node
func VerifyPayment(rpcUrl, address, txid, proof, message string, amount uint64) (bool, error) {
	if !strings.HasSuffix(rpcUrl, "/json_rpc") {
		rpcUrl = strings.TrimSuffix(rpcUrl, "/") + "/json_rpc"
	}

	params, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      "xmr402-core-go",
		"method":  "check_tx_proof",
		"params": map[string]interface{}{
			"txid":      txid,
			"address":   address,
			"message":   message,
			"signature": proof,
		},
	})

	resp, err := http.Post(rpcUrl, "application/json", bytes.NewBuffer(params))
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var rpcResp struct {
		Result struct {
			Good     bool   `json:"good"`
			Received uint64 `json:"received"`
		} `json:"result"`
	}

	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return false, err
	}

	return rpcResp.Result.Good && rpcResp.Result.Received >= amount, nil
}

// HashPayload returns hex SHA-256 of the body
func HashPayload(body []byte) string {
	hash := sha256.Sum256(body)
	return fmt.Sprintf("%x", hash)
}

// GetTimeWindow helper
func GetTimeWindow(window time.Duration) int64 {
	return time.Now().Unix() / int64(window.Seconds())
}
