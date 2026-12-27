package requests

// Data needed for requests to the fluxer API
type Data struct {
	Token      string
	BaseURL    string
	GatewayURL string
	// the amount of times to retry, when a 429 (too many requests) is received
	Retries int
}
