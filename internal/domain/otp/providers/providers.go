package providers

import (
	"strconv"
	"time"

	"github.com/yasinsaee/go-user-service/internal/app/config"
	"github.com/yasinsaee/go-user-service/internal/domain/otp"
)

func NewOTPProvider() otp.OTPProvider {
	providerType := config.GetEnv("OTP_PROVIDER", "")

	switch providerType {
	case "KAVENEGAR":
		apiKey := config.GetEnv("KAVENEGAR_API_KEY", "")
		sender := config.GetEnv("KAVENEGAR_SENDER", "")
		return NewSMSProviderKavenegar(apiKey, sender)

	case "SMTP":
		// SMTP provider

	case "SMSIR":
		apiKey := config.GetEnv("SMSIR_API_KEY", "")
		senderStr := config.GetEnv("SMSIR_SENDER", "")
		message := config.GetEnv("SMSIR_MESSAGE", "")

		sender, err := strconv.Atoi(senderStr)
		if err != nil {
			return nil
		}

		return NewSMSProviderSmsIR(apiKey, sender, message)

	case "MELIPAYAMAK":
		username := config.GetEnv("MELIPAYAMAK_USERNAME", "")
		password := config.GetEnv("MELIPAYAMAK_PASSWORD", "")
		bodyID, err := strconv.Atoi(
			config.GetEnv("MELIPAYAMAK_VERIFY_BODY_ID", "0"),
		)
		if err != nil || bodyID <= 0 {
			return nil
		}

		timeout := config.GetEnv("MELIPAYAMAK_TIMEOUT", "20s")

		return NewSMSProviderMelipayamak(
			username,
			password,
			bodyID,
			parseDuration(timeout),
		)
	}

	return nil
}

func parseDuration(value string) time.Duration {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 20 * time.Second
	}
	return duration
}
