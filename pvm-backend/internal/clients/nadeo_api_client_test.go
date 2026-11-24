package clients

import (
	"sync"
	"testing"
	"time"
)

// TestGetTokenConcurrent reads a cached token from many goroutines at once, as
// the worker and the HTTP handlers do. Run with -race.
func TestGetTokenConcurrent(t *testing.T) {
	client := NewNadeoAPIClient()
	client.tokens["audience"] = &tokenData{accessToken: "cached", expiresAt: time.Now().Add(time.Hour)}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			token, err := client.GetToken("audience")
			if err != nil || token != "cached" {
				t.Errorf("GetToken = %q, %v", token, err)
			}
		}()
	}
	wg.Wait()
}
