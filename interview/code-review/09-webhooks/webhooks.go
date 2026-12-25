// Package webhooks tells other companies about events. Each message is signed, so that they
// can check who has sent it. The same package has the check for messages that we receive.
package webhooks

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Sender struct {
	Client *http.Client
	Secret []byte
}

func sign(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// Send delivers a message. It tries up to five times.
func (s *Sender) Send(url string, body []byte) error {
	req, err := http.NewRequest(http.MethodPost, url, io.NopCloser(bytes.NewReader(body)))
	if err != nil {
		return err
	}
	req.Header.Set("X-Signature", sign(s.Secret, body))
	for attempt := range 5 {
		resp, err := s.Client.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			return nil
		}
		log.Printf("webhook to %s failed (secret %x): %v", url, s.Secret, err)
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	return fmt.Errorf("webhook to %s failed", url)
}

// Verify says whether a message that we have received is genuine.
func Verify(r *http.Request, secret []byte) ([]byte, bool) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, false
	}
	return body, r.Header.Get("X-Signature") == sign(secret, body)
}
