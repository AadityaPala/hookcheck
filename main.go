package main

import (
	"bytes"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

func send(url, secret, eventID string, body []byte) (int, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))

	if err != nil {
		return 0, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Razorpay-Signature", sign(body, secret))
	req.Header.Set("X-Razorpay-Event-Id", eventID)

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)

	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	return res.StatusCode, nil
}

func fail(msg any) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "run" {
		fail("usage: hookcheck run --url URL")
	}

	fs := flag.NewFlagSet("run", flag.ExitOnError)
	url := fs.String("url", "", "webhook URL of your test server")
	amount := fs.Int("amount", 50000, "amount in cents")
	fs.Parse(os.Args[2:])

	secret := os.Getenv("HOOKCHECK_SECRET")

	if *url == "" || secret == "" {
		fail("need --url and the HOOKCHECK_SECRET environment variable")
	}

	body, err := newPaymentEvent(*amount)

	if err != nil {
		fail(err)
	}

	status, err := send(*url, secret, randomID("evt_"), body)

	if err != nil {
		fail(err)
	}

	fmt.Println("server replied:", status)
}