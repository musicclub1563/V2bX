package node

import (
	"log"
	"os"
	"testing"

	"github.com/InazumaV/V2bX/conf"
)

var l *Lego

func init() {
	var err error
	l, err = NewLego(&conf.CertConfig{
		CertMode:   "dns",
		Email:      "test@test.com",
		CertDomain: "test.test.com",
		Provider:   "cloudflare",
		DNSEnv: map[string]string{
			"CF_DNS_API_TOKEN": "123",
		},
		CertFile: "./cert/1.pem",
		KeyFile:  "./cert/1.key",
	})
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

// These tests call the real ACME/DNS APIs with placeholder credentials.
// Run them manually with real credentials; do not run them in CI.
func TestLego_CreateCertByDns(t *testing.T) {
	if os.Getenv("V2BX_ACME_INTEGRATION") == "" {
		t.Skip("set V2BX_ACME_INTEGRATION=1 and configure real DNS credentials to run")
	}
	if err := l.CreateCert(); err != nil {
		t.Error(err)
	}
}

func TestLego_RenewCert(t *testing.T) {
	if os.Getenv("V2BX_ACME_INTEGRATION") == "" {
		t.Skip("set V2BX_ACME_INTEGRATION=1 and configure real DNS credentials to run")
	}
	log.Println(l.RenewCert())
}
