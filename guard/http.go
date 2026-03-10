package guard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var authRegex = regexp.MustCompile(`^XMR402\s+txid="([^"]+)",\s*proof="([^"]+)"$`)

// GuardMiddleware handles HTTP 402 gating
func GuardMiddleware(options RipleyGuardOptions) func(http.Handler) http.Handler {
	if options.ExpireWindow == 0 {
		options.ExpireWindow = 5 * time.Minute
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			timestamp := time.Now().UnixMilli()

			// 1. Instruction Binding
			var payloadHash string
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Body != nil {
				bodyBytes, _ := io.ReadAll(r.Body)
				r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				payloadHash = HashPayload(bodyBytes)
			}

			timeWindow := GetTimeWindow(options.ExpireWindow)
			nonceCtx := NonceContext{
				ClientIp:    getClientIp(r),
				PayloadHash: payloadHash,
				Url:         r.URL.Path,
				Window:      timeWindow,
			}

			expectedNonce := GenerateNonce(options.ServerSecret, nonceCtx)
			prevNonce := GenerateNonce(options.ServerSecret, NonceContext{Window: timeWindow - 1, ..nonceCtx})

			// 2. Challenge
			if authHeader == "" || !strings.HasPrefix(authHeader, "XMR402") {
				challenge := fmt.Sprintf(`XMR402 address="%s", amount="%d", message="%s", timestamp="%d"`,
					options.WalletAddress, options.AmountPiconero, expectedNonce, timestamp)
				w.Header().Set("WWW-Authenticate", challenge)
				w.WriteHeader(http.StatusPaymentRequired)
				fmt.Fprintf(w, `{"error": "TACTICAL_PAYMENT_REQUIRED", "protocol": "XMR402"}`)
				return
			}

			// 3. Parse & Verify
			matches := authRegex.FindStringSubmatch(authHeader)
			if len(matches) != 3 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			txid, proof := matches[1], matches[2]

			isValid, err := VerifyPayment(options.NodeRpcUrl, options.WalletAddress, txid, proof, expectedNonce, options.AmountPiconero)
			if err == nil && !isValid {
				isValid, _ = VerifyPayment(options.NodeRpcUrl, options.WalletAddress, txid, proof, prevNonce, options.AmountPiconero)
			}

			if !isValid {
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprintf(w, `{"error": "INVALID_PROOF"}`)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func getClientIp(r *http.Request) string {
	ip := r.Header.Get("CF-Connecting-IP")
	if ip == "" {
		ip = r.Header.Get("X-Forwarded-For")
	}
	if ip == "" {
		ip = r.RemoteAddr
	}
	return ip
}
