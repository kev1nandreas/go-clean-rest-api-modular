package security

import "testing"

func TestHashAndComparePassword(t *testing.T) {
	hashed, err := HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}

	if err := ComparePassword(hashed, "secret"); err != nil {
		t.Fatal(err)
	}
}
