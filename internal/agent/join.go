package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/irfnmzk/miko/internal/api"
)

const joinLimit = 30 * time.Second

func Join(ctx context.Context, server string, joinToken string, hostKey ssh.Signer, image string) (Link, error) {
	address, err := serverURL(server, JoinPath)
	if err != nil {
		return Link{}, err
	}
	body, err := json.Marshal(api.JoinComputerRequest{Token: joinToken, HostKey: PublicKey(hostKey), Image: image, Protocol: Protocol})
	if err != nil {
		return Link{}, fmt.Errorf("encode join request: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, joinLimit)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address.String(), bytes.NewReader(body))
	if err != nil {
		return Link{}, fmt.Errorf("make join request: %w", err)
	}
	request.Header = versionHeader(image)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return Link{}, fmt.Errorf("join %s: %w", server, err)
	}
	defer response.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if response.StatusCode != http.StatusOK {
		return Link{}, fmt.Errorf("join %s: %s %s", server, response.Status, strings.TrimSpace(string(answer)))
	}
	var joined api.JoinComputerResponse
	if err := json.Unmarshal(answer, &joined); err != nil {
		return Link{}, fmt.Errorf("read join answer: %w", err)
	}
	return Link{Server: server, ComputerID: joined.ComputerID, Token: joined.Token, ServerKey: joined.ServerKey}, nil
}
