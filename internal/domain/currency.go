package domain

import "strings"

func ParseCurrencyPair(code string) (string, bool) {
	code = strings.ToUpper(strings.TrimSpace(code))
	switch code {
	case "USD/EUR", "USD/MXN", "EUR/USD", "EUR/MXN", "MXN/USD", "MXN/EUR":
		return code, true
	default:
		return "", false
	}
}
