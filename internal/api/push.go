package api

type PushKey struct {
	PublicKey string `json:"publicKey"`
}

type PushSubscriptionKeys struct {
	P256DH string `json:"p256dh"`
	Auth   string `json:"auth"`
}

type PushSubscription struct {
	Endpoint string               `json:"endpoint"`
	Keys     PushSubscriptionKeys `json:"keys"`
}

type RemovePushSubscriptionRequest struct {
	Endpoint string `json:"endpoint"`
}

type PushTestResult struct {
	Sent int `json:"sent"`
}

const EventNotice EventType = "notice"

type PushNotice struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}
