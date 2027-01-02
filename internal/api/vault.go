package api

const ItemSecret ItemKind = "secret"

const EventVaultChanged EventType = "vault.changed"

const (
	SecretFieldSite     = "site"
	SecretFieldUser     = "username"
	SecretFieldPassword = "password"
	SecretFieldTOTP     = "totp"
)

type SecretKind string

const (
	SecretKindLogin  SecretKind = "login"
	SecretKindSecret SecretKind = "secret"
)

type SecretField struct {
	Name string `json:"name"`
	File bool   `json:"file"`
}

type Secret struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Kind       SecretKind    `json:"kind"`
	Site       string        `json:"site"`
	Fields     []SecretField `json:"fields"`
	LastUsedAt string        `json:"lastUsedAt"`
	LastUsedBy string        `json:"lastUsedBy"`
	CreatedAt  string        `json:"createdAt"`
	UpdatedAt  string        `json:"updatedAt"`
}

type SecretFieldInput struct {
	Name  string `json:"name"`
	File  bool   `json:"file"`
	Value string `json:"value"`
	Keep  bool   `json:"keep"`
}

type SaveSecretRequest struct {
	Name   string             `json:"name"`
	Fields []SecretFieldInput `json:"fields"`
}

type SecretUseKind string

const (
	SecretUseSignIn SecretUseKind = "sign_in"
	SecretUseEnv    SecretUseKind = "use"
)

type SecretApproval string

const (
	SecretApproved  SecretApproval = "approved"
	SecretAutomatic SecretApproval = "automatic"
	SecretRejected  SecretApproval = "rejected"
)

type SecretUse struct {
	ID         string         `json:"id"`
	SecretName string         `json:"secretName"`
	BotID      string         `json:"botId"`
	Kind       SecretUseKind  `json:"kind"`
	Approval   SecretApproval `json:"approval"`
	CreatedAt  string         `json:"createdAt"`
}

type BotSecretAccess struct {
	BotID       string `json:"botId"`
	AlwaysAllow bool   `json:"alwaysAllow"`
}

type SecretUsePage struct {
	Activity         []SecretUse `json:"activity"`
	HasOlderActivity bool        `json:"hasOlderActivity"`
}

type Vault struct {
	Secrets          []Secret          `json:"secrets"`
	Bots             []BotSecretAccess `json:"bots"`
	Activity         []SecretUse       `json:"activity"`
	HasOlderActivity bool              `json:"hasOlderActivity"`
}

type SetAlwaysAllowRequest struct {
	AlwaysAllow bool `json:"alwaysAllow"`
}

type SecretCardAction string

const (
	SecretCardUse  SecretCardAction = "use"
	SecretCardSave SecretCardAction = "save"
)

type SecretCardState string

const (
	SecretCardPending  SecretCardState = "pending"
	SecretCardApproved SecretCardState = "approved"
	SecretCardRejected SecretCardState = "rejected"
	SecretCardSaved    SecretCardState = "saved"
)

type SecretCard struct {
	BotID      string           `json:"botId"`
	Action     SecretCardAction `json:"action"`
	Secret     string           `json:"secret"`
	Kind       SecretUseKind    `json:"kind"`
	SecretKind SecretKind       `json:"secretKind"`
	Site       string           `json:"site"`
	Fields     []SecretField    `json:"fields"`
	State      SecretCardState  `json:"state"`
}

type ApproveSecretRequest struct {
	Always bool `json:"always"`
}
