package netwatch

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRoutesLive(t *testing.T) {
	if os.Getenv("ZASLON_NET_TEST") == "" {
		t.Skip("set ZASLON_NET_TEST=1 (asks claude.ai and others over the network)")
	}
	got := Routes(context.Background(), []string{"claude.ai", "api.anthropic.com", "chatgpt.com", "api.openai.com", "www.perplexity.ai"}, 6*time.Second)
	for d, r := range got {
		t.Logf("%s: country=%s ip_set=%v", d, r.Country, r.IP != "")
	}
	if len(got) == 0 {
		t.Fatal("no service answered")
	}
}
