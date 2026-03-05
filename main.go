package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// RipleyGuardOptions defines the configuration for the middleware
type RipleyGuardOptions struct {
	NodeRpcUrl     string
	WalletAddress  string
	AmountPiconero uint64
	ServerSecret   string
	ExpireWindow   time.Duration
}

// authRegex parses the IETF-compliant Authorization header for XMR402
var authRegex = regexp.MustCompile(`^XMR402\s+txid="([^"]+)",\s*proof="([^"]+)"$`)

// GenerateNonce creates a stateless, time-windowed nonce
func GenerateNonce(r *http.Request, secret string, window time.Duration, offset int64, bodyHash string) string {
	timeWindow := (time.Now().Unix() / int64(window.Seconds())) + offset
	clientIp := r.Header.Get("CF-Connecting-IP")
	if clientIp == "" {
		clientIp = r.Header.Get("X-Forwarded-For")
	}
	if clientIp == "" {
		clientIp = r.RemoteAddr
	}

	rawData := fmt.Sprintf("%s:%s:%s:%d:%s", clientIp, bodyHash, r.URL.Path, timeWindow, secret)
	hash := sha256.Sum256([]byte(rawData))
	return fmt.Sprintf("%x", hash)[:16]
}

// VerifyProofOnChain calls the Monero RPC node to verify the tx proof
func VerifyProofOnChain(nodeUrl, address, txid, proof, message string, expectedAmount uint64) (bool, error) {
	if !strings.HasSuffix(nodeUrl, "/json_rpc") {
		nodeUrl = strings.TrimSuffix(nodeUrl, "/") + "/json_rpc"
	}

	requestBody, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      "ripley-guard-go",
		"method":  "check_tx_proof",
		"params": map[string]interface{}{
			"txid":      txid,
			"address":   address,
			"message":   message,
			"signature": proof,
		},
	})

	resp, err := http.Post(nodeUrl, "application/json", bytes.NewBuffer(requestBody))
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

	return rpcResp.Result.Good && rpcResp.Result.Received >= expectedAmount, nil
}

// GuardMiddleware creates the XMR402 gating middleware
func GuardMiddleware(options RipleyGuardOptions, next http.Handler) http.Handler {
	if options.ExpireWindow == 0 {
		options.ExpireWindow = 5 * time.Minute
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		timestamp := time.Now().UnixMilli()

		// Instruction Binding: Hash the body
		var bodyHash string
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Body != nil {
			bodyBytes, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes)) // Restore body for next handler
			hash := sha256.Sum256(bodyBytes)
			bodyHash = fmt.Sprintf("%x", hash)
		}

		expectedNonce := GenerateNonce(r, options.ServerSecret, options.ExpireWindow, 0, bodyHash)
		prevNonce := GenerateNonce(r, options.ServerSecret, options.ExpireWindow, -1, bodyHash)

		// 1. Challenge: Issue XMR402 challenge if header is missing or incorrect
		if authHeader == "" || !strings.HasPrefix(authHeader, "XMR402") {
			challenge := fmt.Sprintf(`XMR402 address="%s", amount="%d", message="%s", timestamp="%d"`, 
				options.WalletAddress, options.AmountPiconero, expectedNonce, timestamp)
			
			w.Header().Set("WWW-Authenticate", challenge)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusPaymentRequired)
			fmt.Fprintf(w, `{"error": "TACTICAL_PAYMENT_REQUIRED", "protocol": "XMR402"}`)
			return
		}

		// 2. Parse: Extract TXID and Proof from Authorization header
		matches := authRegex.FindStringSubmatch(authHeader)
		if len(matches) != 3 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error": "INVALID_XMR402_FORMAT"}`)
			return
		}
		txid, proof := matches[1], matches[2]

		// 3. Verify: Check proof against Monero nodes
		isValid, err := VerifyProofOnChain(options.NodeRpcUrl, options.WalletAddress, txid, proof, expectedNonce, options.AmountPiconero)
		
		if err == nil && !isValid {
			// Grace period: check previous time window
			isValid, err = VerifyProofOnChain(options.NodeRpcUrl, options.WalletAddress, txid, proof, prevNonce, options.AmountPiconero)
		}

		if err != nil || !isValid {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprintf(w, `{"error": "INVALID_PROOF_OR_FUNDS_MISSING"}`)
			return
		}
		
		// 4. Grant: Proceed to protected content
		next.ServeHTTP(w, r)
	})
}

func main() {
	options := RipleyGuardOptions{
		NodeRpcUrl:     "http://127.0.0.1:18081/json_rpc",
		WalletAddress:  "888tNkbaB65ad3hgE9R916PP56bdz1c9v...",
		AmountPiconero: 1000000,
		ServerSecret:   "your-tactical-secret",
	}

	mux := http.NewServeMux()
	mux.Handle("/protected", GuardMiddleware(options, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message": "Access Granted! XMR402 IETF flow verified.", "implementation": "Go"}`)
	})))

	fmt.Println("Ripley Guard (Go) - IETF Standard - Listening on :8080")
	http.ListenAndServe(":8080", mux)
}
