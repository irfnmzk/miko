package connection

import (
	"encoding/json"
	"fmt"

	"golang.org/x/oauth2"
)

type credentials struct {
	OAuth *oauthCredentials `json:"oauth,omitempty"`
}

type oauthCredentials struct {
	ClientID      string        `json:"clientId"`
	ClientSecret  string        `json:"clientSecret,omitempty"`
	AuthURL       string        `json:"authUrl"`
	TokenURL      string        `json:"tokenUrl"`
	AuthStyle     int           `json:"authStyle"`
	Scopes        []string      `json:"scopes,omitempty"`
	RedirectURL   string        `json:"redirectUrl"`
	RevocationURL string        `json:"revocationUrl,omitempty"`
	Token         *oauth2.Token `json:"token"`
}

func (oauth *oauthCredentials) config() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     oauth.ClientID,
		ClientSecret: oauth.ClientSecret,
		Endpoint:     oauth2.Endpoint{AuthURL: oauth.AuthURL, TokenURL: oauth.TokenURL, AuthStyle: oauth2.AuthStyle(oauth.AuthStyle)},
		Scopes:       oauth.Scopes,
		RedirectURL:  oauth.RedirectURL,
	}
}

func oauthFromConfig(config *oauth2.Config, token *oauth2.Token) *oauthCredentials {
	return &oauthCredentials{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		AuthURL:      config.Endpoint.AuthURL,
		TokenURL:     config.Endpoint.TokenURL,
		AuthStyle:    int(config.Endpoint.AuthStyle),
		Scopes:       config.Scopes,
		RedirectURL:  config.RedirectURL,
		Token:        token,
	}
}

func (service *Service) sealCredentials(value credentials) ([]byte, error) {
	plaintext, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode credentials: %w", err)
	}
	return service.sealer.seal(plaintext)
}

func (service *Service) openCredentials(ciphertext []byte) (credentials, error) {
	plaintext, err := service.sealer.open(ciphertext)
	if err != nil {
		return credentials{}, err
	}
	var value credentials
	if err := json.Unmarshal(plaintext, &value); err != nil {
		return credentials{}, fmt.Errorf("decode credentials: %w", err)
	}
	return value, nil
}
