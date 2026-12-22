package money

import "testing"

func TestFormatINR(t *testing.T) {
	if got := FormatINR(12345678); got != "₹1,23,456.78" {
		t.Fatalf("got %s", got)
	}
}

func TestConvertUSDToINR(t *testing.T) {
	// $1.00 at 83.50 = ₹83.50 = 8350 paise
	if got := ConvertUSDToINR(100, 83_500_000); got != 8350 {
		t.Fatalf("got %d", got)
	}
}
