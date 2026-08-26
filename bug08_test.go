package configkit_test

import (
	"context"
	"strings"
	"testing"

	"github.com/LYH2263/go-configkit/internal/vault"
)

func TestBug08_VaultPutRollsBackOnEncrypt(t *testing.T) {
	v := vault.New()
	err := v.Put(context.Background(), "api_key", strings.Repeat("x", 0))
	if err == nil {
		t.Fatal("expected encrypt error on empty secret")
	}
	keys := v.Keys()
	for _, k := range keys {
		if k == "api_key" {
			t.Fatal("vault must not retain key after encrypt failure")
		}
	}
}
