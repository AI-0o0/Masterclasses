package worker

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/ledgerly/internal/platform/cryptobox"
	"example.com/ledgerly/internal/repository/postgres"
)

type Webhooks struct {
	Store  *postgres.Store
	Box    *cryptobox.Box
	Client *http.Client
}

func (w *Webhooks) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := w.deliverBatch(ctx); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
func (w *Webhooks) deliverBatch(ctx context.Context) error {
	items, err := w.Store.DueWebhooks(ctx, 25)
	if err != nil {
		return err
	}
	for _, item := range items {
		secret, err := w.Box.Open(item.EncryptedSecret)
		if err != nil {
			_ = w.Store.FinishWebhook(ctx, item, 0, err)
			continue
		}
		if err := safeWebhookURL(ctx, item.URL); err != nil {
			_ = w.Store.FinishWebhook(ctx, item, 0, err)
			continue
		}
		client := w.Client
		if client == nil {
			client = safeClient()
		}
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, secret)
		_, _ = mac.Write([]byte(timestamp + "."))
		_, _ = mac.Write(item.Payload)
		signature := hex.EncodeToString(mac.Sum(nil))
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, item.URL, strings.NewReader(string(item.Payload)))
		status := 0
		if err == nil {
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-Ledgerly-Event-ID", item.EventID)
			request.Header.Set("X-Ledgerly-Signature", "t="+timestamp+",v1="+signature)
			var response *http.Response
			response, err = client.Do(request)
			if err == nil {
				status = response.StatusCode
				_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
				_ = response.Body.Close()
			}
		}
		if finishErr := w.Store.FinishWebhook(ctx, item, status, err); finishErr != nil {
			return finishErr
		}
	}
	return nil
}

func safeWebhookURL(ctx context.Context, raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return errors.New("webhook destination is not allowed")
	}
	host := parsed.Hostname()
	if host == "localhost" || host == "" {
		return errors.New("webhook destination is not allowed")
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return errors.New("webhook host could not be resolved")
	}
	for _, item := range ips {
		if unsafeIP(item.IP) {
			return errors.New("webhook resolves to a non-public address")
		}
	}
	return nil
}
func unsafeIP(ip net.IP) bool {
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}
func safeClient() *http.Client {
	dialer := &net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		for _, item := range ips {
			if unsafeIP(item.IP) {
				return nil, errors.New("webhook destination is not public")
			}
		}
		var last error
		for _, item := range ips {
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(item.IP.String(), port))
			if err == nil {
				return conn, nil
			}
			last = err
		}
		return nil, fmt.Errorf("dial webhook host: %w", last)
	}}
	return &http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
