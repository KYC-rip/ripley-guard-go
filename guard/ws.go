package guard

import (
	"encoding/json"
	"fmt"
	"time"
)

// XMR402Frame defines the v2.0 Relay JSON protocol
type XMR402Frame struct {
	Type      string `json:"type"`
	Address   string `json:"address,omitempty"`
	Amount    string `json:"amount,omitempty"`
	Message   string `json:"message,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Txid      string `json:"txid,omitempty"`
	Proof     string `json:"proof,omitempty"`
}

// CreateChallengeFrame generates a PAYMENT_CHALLENGE JSON frame
func CreateChallengeFrame(options RipleyGuardOptions, clientId, intent string) ([]byte, error) {
	timeWindow := GetTimeWindow(options.ExpireWindow)
	nonceCtx := NonceContext{
		ClientIp:    clientId,
		PayloadHash: intent,
		Url:         "ws://relay",
		Window:      timeWindow,
	}

	nonce := GenerateNonce(options.ServerSecret, nonceCtx)
	
	frame := XMR402Frame{
		Type:      "PAYMENT_CHALLENGE",
		Address:   options.WalletAddress,
		Amount:    fmt.Sprintf("%d", options.AmountPiconero),
		Message:   nonce,
		Timestamp: fmt.Sprintf("%d", time.Now().UnixMilli()),
	}

	return json.Marshal(frame)
}

// VerifyProofFrame checks a PAYMENT_PROOF frame
func VerifyProofFrame(options RipleyGuardOptions, frame XMR402Frame) (bool, error) {
	if frame.Type != "PAYMENT_PROOF" {
		return false, fmt.Errorf("invalid frame type")
	}

	return VerifyPayment(options.NodeRpcUrl, options.WalletAddress, frame.Txid, frame.Proof, frame.Message, options.AmountPiconero)
}
