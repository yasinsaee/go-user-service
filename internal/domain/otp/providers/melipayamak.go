package providers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	melipayamakSDK "github.com/Melipayamak/melipayamak-Go-golang/soap"
)

type SMSProviderMelipayamak struct {
	Username   string
	Password   string
	LineNumber string
	HTTPClient *http.Client
	client     *melipayamakSDK.SOAPClient
}

func NewSMSProviderMelipayamak(
	username string,
	password string,
	sender string,
	timeout time.Duration,
) *SMSProviderMelipayamak {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	httpClient := &http.Client{
		Timeout: timeout,
	}

	return &SMSProviderMelipayamak{
		Username:   username,
		Password:   password,
		LineNumber: strings.TrimSpace(sender),
		HTTPClient: httpClient,
		client: melipayamakSDK.NewSOAPClient(
			username,
			password,
			httpClient,
		),
	}
}

// Send sends a regular SMS using the dedicated sender number.
func (s *SMSProviderMelipayamak) Send(
	receiver string,
	message string,
) error {
	receiver = strings.TrimSpace(receiver)

	if receiver == "" {
		return fmt.Errorf("melipayamak: receiver is empty")
	}
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("melipayamak: message is empty")
	}
	if s.LineNumber == "" {
		return fmt.Errorf("melipayamak: sender number is empty")
	}

	_, err := s.client.SendSimpleSMS2(
		context.Background(),
		receiver,
		s.LineNumber,
		message,
		false,
	)
	if err != nil {
		return fmt.Errorf("melipayamak send sms: %w", err)
	}

	return nil
}

// SendPattern sends SMS through a shared service line and approved pattern.
func (s *SMSProviderMelipayamak) SendPattern(
	receiver string,
	bodyID int,
	params ...string,
) error {
	receiver = strings.TrimSpace(receiver)

	if receiver == "" {
		return fmt.Errorf("melipayamak: receiver is empty")
	}
	if bodyID <= 0 {
		return fmt.Errorf("melipayamak: invalid pattern body id")
	}
	if len(params) == 0 {
		return fmt.Errorf("melipayamak: pattern parameters are empty")
	}

	for i, param := range params {
		if strings.TrimSpace(param) == "" {
			return fmt.Errorf("melipayamak: parameter %d is empty", i)
		}
	}

	_, err := s.client.SendByBaseNumber(
		context.Background(),
		params,
		receiver,
		bodyID,
	)
	if err != nil {
		return fmt.Errorf("melipayamak send pattern: %w", err)
	}

	return nil
}