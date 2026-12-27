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
	BodyID     int
	HTTPClient *http.Client
	client     *melipayamakSDK.SOAPClient
}

func NewSMSProviderMelipayamak(
	username string,
	password string,
	bodyID int,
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
		BodyID:     bodyID,
		HTTPClient: httpClient,
		client: melipayamakSDK.NewSOAPClient(
			username,
			password,
			httpClient,
		),
	}
}

// Send sends OTP using the approved shared service pattern.
func (s *SMSProviderMelipayamak) Send(
	receiver string,
	code string,
) error {
	receiver = strings.TrimSpace(receiver)
	code = strings.TrimSpace(code)

	if receiver == "" {
		return fmt.Errorf("melipayamak: receiver is empty")
	}

	if code == "" {
		return fmt.Errorf("melipayamak: verification code is empty")
	}

	if s.BodyID <= 0 {
		return fmt.Errorf("melipayamak: invalid verification pattern body id")
	}

	_, err := s.client.SendByBaseNumber(
		context.Background(),
		[]string{code},
		receiver,
		s.BodyID,
	)
	if err != nil {
		return fmt.Errorf("melipayamak send verification sms: %w", err)
	}

	return nil
}
