package dontforget

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// EmailPath is the Emailer's path. The recipient's address is in the JSON body.
const EmailPath = "/Emailer/email"

// EmailSender sends an email. The application depends on this interface, so tests can replace the Emailer.
type EmailSender interface {
	SendEmail(ctx context.Context, email EmailRequest) error
}

// EmailerError is returned when the Emailer does not accept an email.
type EmailerError struct {
	Status int
}

func (e *EmailerError) Error() string {
	return fmt.Sprintf("emailer responded with HTTP %d", e.Status)
}

// EmailerClient sends emails to the Emailer over HTTP.
type EmailerClient struct {
	baseURL string
	http    *http.Client
}

// NewEmailerClient returns a client for the Emailer at baseURL, for example "http://localhost:8080".
func NewEmailerClient(baseURL string) *EmailerClient {
	return &EmailerClient{baseURL: strings.TrimRight(baseURL, "/"), http: http.DefaultClient}
}

// SendEmail POSTs the email to the Emailer.
func (c *EmailerClient) SendEmail(ctx context.Context, email EmailRequest) error {
	body, err := json.Marshal(email)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+EmailPath, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &EmailerError{Status: resp.StatusCode}
	}
	return nil
}
