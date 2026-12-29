package model

// Message is a single role and content pair in a model conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Request describes an inference request to a model.
type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	Stream      bool      `json:"stream"`
}
