package money

import (
	"fmt"
	"math"
)

// Minor is an integer amount in paise (INR) or cents (USD).
type Minor = int64

func Abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func RoundINR(rupees float64) int64 {
	return int64(math.Round(rupees * 100))
}

func FormatINR(minor int64) string {
	sign := ""
	if minor < 0 {
		sign = "-"
		minor = -minor
	}
	rupees := minor / 100
	paise := minor % 100
	return fmt.Sprintf("%s₹%s.%02d", sign, indianGroup(rupees), paise)
}

func indianGroup(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	head := s[:len(s)-3]
	tail := s[len(s)-3:]
	var parts []string
	for len(head) > 2 {
		parts = append([]string{head[len(head)-2:]}, parts...)
		head = head[:len(head)-2]
	}
	if head != "" {
		parts = append([]string{head}, parts...)
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += "," + p
	}
	return out + "," + tail
}

// ConvertUSDToINR converts USD cents to INR paise using a USDINR rate in micros
// (83.50 INR per USD == 83_500_000).
func ConvertUSDToINR(usdCents int64, rateMicros int64) int64 {
	if rateMicros == 0 {
		return 0
	}
	// usdCents/100 * rate = INR; *100 = paise
	// paise = usdCents * rateMicros / 1_000_000
	return (usdCents*rateMicros + 500_000) / 1_000_000
}
