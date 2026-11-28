// Package dontforget reads book suggestions from Kafka and emails each one to the Emailer. It mirrors
// the Java and Node Don't Forget demos.
package dontforget

import (
	"fmt"
	"strings"
)

// SuggestionMessage is one message on the suggestions topic, as Avro records. The tags match the field names in the schema.
type SuggestionMessage struct {
	Email      string         `avro:"email"`
	Suggestion BookSuggestion `avro:"suggestion"`
}

// BookSuggestion is the book the message suggests.
type BookSuggestion struct {
	Name    string   `avro:"name"`
	Edition string   `avro:"edition"`
	Format  string   `avro:"format"`
	Authors []string `avro:"authors"`
}

// EmailRequest is the body POSTed to the Emailer.
type EmailRequest struct {
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

const subject = "Don't forget to check this out!"

// EmailFor builds the email for a suggestion.
func EmailFor(message SuggestionMessage) EmailRequest {
	suggestion := message.Suggestion
	body := fmt.Sprintf("We think you've recently considered %s (%s). The %s edition is available in %s!",
		suggestion.Name, Surnames(suggestion.Authors), suggestion.Edition, suggestion.Format)
	return EmailRequest{Email: message.Email, Subject: subject, Body: body}
}

// Surnames returns the first word of each author's name, joined with commas: "Fowler Martin" becomes "Fowler".
func Surnames(authors []string) string {
	surnames := make([]string, 0, len(authors))
	for _, author := range authors {
		words := strings.Fields(author)
		if len(words) > 0 {
			surnames = append(surnames, words[0])
		}
	}
	return strings.Join(surnames, ", ")
}
