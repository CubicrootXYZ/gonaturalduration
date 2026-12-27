package gonaturalduration

import (
	"testing"
	"time"
)

func TestParseWithRemainder(t *testing.T) {
	for _, tt := range []struct {
		text string
		want time.Duration
		left string
	}{
		{"Call 2 HOURS later", 2 * time.Hour, "Call later"},
		{"Bake 1 hour, 15 minutes and 3 seconds!", time.Hour + 15*time.Minute + 3*time.Second, "Bake!"},
		{"2 Days  1 hour", 49 * time.Hour, ""},
		{"5 seconds  Wake UP", 5 * time.Second, "Wake UP"},
		{"In  10 minutes", 10 * time.Minute, "In"},
		{"Wait 0 days then 3 days", 0, "Wait then 3 days"},
		{"Stay 2 days here  3 hours more", 48*time.Hour + 3*time.Hour, "Stay here more"},
		{"café  1 minute à Paris", time.Minute, "café à Paris"},
		{"Keep  this 2 hourly rate", 0, "Keep  this 2 hourly rate"},
		{"-1 second ago", -time.Second, "ago"},
		{"1.5 days", 0, "1.5 days"},
		{"  no  match ", 0, "  no  match "},
	} {
		got, left := ParseWithRemainder(tt.text)
		if got != tt.want || left != tt.left {
			t.Errorf("%q: got (%v, %q), want (%v, %q)", tt.text, got, left, tt.want, tt.left)
		}
	}
}
