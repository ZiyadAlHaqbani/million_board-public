package auth

import (
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	long := strings.Repeat("ك", 200)
	for _, password := range []string{"pw", long} {
		hash, err := hashPassword(password)
		if err != nil {
			t.Fatal(err)
		}
		if correct, legacy := checkPassword(hash, password); !correct || legacy {
			t.Errorf("correct=%v legacy=%v", correct, legacy)
		}
		for _, wrong := range []string{"", hash, password + "x"} {
			if correct, _ := checkPassword(hash, wrong); correct {
				t.Errorf("accepted %q", wrong)
			}
		}
	}
}

// the expected values come from the old javascript function
func TestLegacyPassword(t *testing.T) {
	for password, hash := range map[string]string{
		"pw":                     "59792c",
		"password123":            "14f8e84e",
		"كلمة السر":              "a7025669",
		"🎮 game":                 "f86bc549",
		strings.Repeat("x", 200): "3233a3c5",
	} {
		if correct, legacy := checkPassword(hash, password); !correct || !legacy {
			t.Errorf("%q: correct=%v legacy=%v", password, correct, legacy)
		}
		if correct, _ := checkPassword(hash, hash); correct {
			t.Errorf("%q: the hash itself was accepted as a password", password)
		}
	}
}
