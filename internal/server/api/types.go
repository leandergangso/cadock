package api

type ErrDefaultResponse struct {
	Msg    string   `json:"message,omitempty"`
	Errors []string `json:"errors,omitempty"`
}
