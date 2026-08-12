package squads

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrRPCRequestFailed = errors.New("rpc request failed")
)

type SolanaLiveAdapter struct {
	RPCURL string
	Client *http.Client
}

type SolanaRPCResponse struct {
	Jsonrpc string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Result  string `json:"result"`
	Error   any    `json:"error"`
}

func NewSolanaLiveAdapter(
	url string,
) *SolanaLiveAdapter {

	return &SolanaLiveAdapter{
		RPCURL: url,
		Client: &http.Client{},
	}
}

func (s *SolanaLiveAdapter) SendRawTransaction(
	rawTx string,
) (*SolanaRPCResponse, error) {

	if rawTx == "" {
		return nil, errors.New("empty raw transaction")
	}

	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "sendTransaction",
		"params": []any{
			rawTx,
			map[string]any{
				"encoding":            "base64",
				"preflightCommitment": "confirmed",
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := s.Client.Post(
		s.RPCURL,
		"application/json",
		bytes.NewReader(body),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"rpc post failed: %v",
			err,
		)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"rpc http status: %s",
			resp.Status,
		)
	}

	var result SolanaRPCResponse

	err = json.NewDecoder(resp.Body).Decode(&result)

	if err != nil {
		return nil, fmt.Errorf(
			"rpc decode failed: %v",
			err,
		)
	}

	if result.Error != nil {
		return nil, fmt.Errorf(
			"solana rpc error: %v",
			result.Error,
		)
	}

	if result.Result == "" {
		return nil, errors.New(
			"empty transaction signature returned",
		)
	}

	return &result, nil
}
