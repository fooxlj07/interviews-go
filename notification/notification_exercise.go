package notification

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/smtp"
	"os"
	"sync"
	"time"
)

type User struct {
	ID    int
	Email string
	Phone string
}

type Notifier interface {
	NotifyUser(ctx context.Context, user User, message string) error
	NotifyAll(ctx context.Context, users []User, message string) error
}

type notifier struct {
	smtpAddr   string
	smtpAuth   smtp.Auth
	smsURL     string
	httpClient *http.Client
}

func NewNotifier() Notifier {
	auth := smtp.PlainAuth("", os.Getenv("SMTP_USER"), os.Getenv("SMTP_PASS"), "smtp.gmail.com")
	return &notifier{
		smtpAddr:   "smtp.gmail.com:587",
		smtpAuth:   auth,
		smsURL:     "https://api.smsprovider.com/send",
		httpClient: &http.Client{},
	}
}

func (n *notifier) NotifyUser(ctx context.Context, user User, message string) error {
	var errs []error

	if err := smtp.SendMail(n.smtpAddr, n.smtpAuth, os.Getenv("SMTP_USER"), []string{user.Email}, []byte(message)); err != nil {
		errs = append(errs, err)
	}

	smsCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(smsCtx, http.MethodPost, n.smsURL, bytes.NewReader([]byte(message)))
	if err != nil {
		errs = append(errs, err)
	} else {
		req.Header.Set("Content-Type", "application/json")
		resp, err := n.httpClient.Do(req)
		if err != nil {
			errs = append(errs, err)
		} else {
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				errs = append(errs, fmt.Errorf("sms failed: %d", resp.StatusCode))
			}
		}
	}

	return errors.Join(errs...)
}

func (n *notifier) NotifyAll(ctx context.Context, users []User, message string) error {
	var errs []error
	mu := sync.Mutex{}
	wg := sync.WaitGroup{}
	wg.Add(len(users))
	for _, user := range users {
		go func() {
			defer wg.Done()
			if err := n.NotifyUser(ctx, user, message); err != nil {
				mu.Lock()
				errs = append(errs, err)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}
