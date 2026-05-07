package emailtpl

import (
	"fmt"

	"github.com/preslavrachev/gomjml/mjml"
)

type GeneralMailBody struct {
	AppName    string
	Title      string
	Messages   []string
	ButtonName string
	ButtonHref string
}

// GetGeneralMailBody returns the TEXT and HTML body for the email template.
func GetGeneralEmail(body GeneralMailBody) (TEXT, HTML, error) {
	textBody, err := parseTemplate("general.txt", body)
	if err != nil {
		return "", "", fmt.Errorf("parse text file: %w", err)
	}
	mjmlBody, err := parseTemplate("general.mjml", body)
	if err != nil {
		return "", "", fmt.Errorf("parse mjml file: %w", err)
	}
	htmlBody, err := mjml.Render(mjmlBody)
	if err != nil {
		return "", "", fmt.Errorf("render mjml: %w", err)
	}
	return textBody, htmlBody, nil
}
