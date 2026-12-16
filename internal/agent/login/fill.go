package login

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

const (
	fillTimeout  = 90 * time.Second
	stepLimit    = 4
	pageWait     = 10 * time.Second
	settleLimit  = 10 * time.Second
	pollInterval = 500 * time.Millisecond
)

type Request struct {
	Site     string `json:"site"`
	Username string `json:"username"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

type pageFields struct {
	Href           string `json:"href"`
	Username       bool   `json:"username"`
	UsernameFilled bool   `json:"usernameFilled"`
	Password       bool   `json:"password"`
	Code           bool   `json:"code"`
}

type progress struct {
	username bool
	password bool
	code     bool
}

func Run(ctx context.Context, botID string, input io.Reader, output io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, fillTimeout)
	defer cancel()
	var request Request
	if err := json.NewDecoder(input).Decode(&request); err != nil {
		return fmt.Errorf("read the login request: %w", err)
	}
	outcome, err := fill(ctx, botID, request)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, outcome)
	return err
}

func fill(ctx context.Context, botID string, request Request) (string, error) {
	host := siteHost(request.Site)
	if host == "" {
		return "", errors.New("the secret's site is not a valid URL")
	}
	debugPort, err := ensureBrowser(ctx, botID)
	if err != nil {
		return "", err
	}
	page, found, err := waitForPageOn(ctx, debugPort, host)
	if err != nil {
		return "", err
	}
	if !found {
		return fmt.Sprintf("not signed in: no open page on %s. Open its sign-in page in your browser first, then call sign_in again.", host), nil
	}
	connection, err := connect(ctx, page)
	if err != nil {
		return "", err
	}
	defer connection.close()
	return fillSteps(ctx, connection, host, request)
}

func ensureBrowser(ctx context.Context, botID string) (string, error) {
	output, err := exec.CommandContext(ctx, "miko-desktop", "ensure", botID).Output()
	if err != nil {
		return "", fmt.Errorf("start the browser: %w", err)
	}
	parts := strings.Fields(string(output))
	if len(parts) < 2 {
		return "", errors.New("start the browser: no debugging port")
	}
	return parts[1], nil
}

func waitForPageOn(ctx context.Context, debugPort string, host string) (target, bool, error) {
	deadline := time.Now().Add(pageWait)
	for {
		found, err := pages(ctx, debugPort)
		if err != nil && time.Now().After(deadline) {
			return target{}, false, err
		}
		for _, page := range found {
			if onSite(page.URL, host) {
				return page, true, nil
			}
		}
		if err == nil || time.Now().After(deadline) {
			return target{}, false, nil
		}
		if !pause(ctx, pollInterval) {
			return target{}, false, ctx.Err()
		}
	}
}

func fillSteps(ctx context.Context, connection *cdpConnection, host string, request Request) (string, error) {
	done := progress{}
	for step := 0; step < stepLimit; step++ {
		fields, err := readFields(ctx, connection)
		if err != nil {
			return "", err
		}
		if !onSite(fields.Href, host) {
			return leftSite(done, fields.Href, host), nil
		}
		typed, refusal, err := typeStep(ctx, connection, fields, request, &done)
		if err != nil || refusal != "" {
			return refusal, err
		}
		if !typed {
			return finalOutcome(done, fields), nil
		}
		if err := submit(ctx, connection); err != nil {
			return "", err
		}
		if err := waitForChange(ctx, connection, fields); err != nil {
			return "", err
		}
	}
	fields, err := readFields(ctx, connection)
	if err != nil {
		return "", err
	}
	if !onSite(fields.Href, host) {
		return leftSite(done, fields.Href, host), nil
	}
	return finalOutcome(done, fields), nil
}

func typeStep(ctx context.Context, connection *cdpConnection, fields pageFields, request Request, done *progress) (bool, string, error) {
	typed := false
	if fields.Username && !done.username && !done.password {
		if err := typeInto(ctx, connection, "username", request.Username); err != nil {
			return false, "", err
		}
		done.username, typed = true, true
	}
	if fields.Password && !done.password {
		if err := typeInto(ctx, connection, "password", request.Password); err != nil {
			return false, "", err
		}
		done.password, typed = true, true
	}
	if fields.Code && !fields.Password && !done.code {
		if request.Code == "" {
			return false, "not signed in: the page asks for a one-time code and the secret has no totp field. Use request_takeover for this step.", nil
		}
		if err := typeInto(ctx, connection, "code", request.Code); err != nil {
			return false, "", err
		}
		done.code, typed = true, true
	}
	return typed, "", nil
}

func typeInto(ctx context.Context, connection *cdpConnection, kind string, value string) error {
	var focused bool
	if err := connection.evaluate(ctx, focusFieldScript(kind), &focused); err != nil {
		return err
	}
	if !focused {
		return fmt.Errorf("could not focus the %s field", kind)
	}
	return connection.insertText(ctx, value)
}

func submit(ctx context.Context, connection *cdpConnection) error {
	var submitted bool
	if err := connection.evaluate(ctx, submitScript, &submitted); err != nil {
		return err
	}
	if submitted {
		return nil
	}
	return connection.pressEnter(ctx)
}

func readFields(ctx context.Context, connection *cdpConnection) (pageFields, error) {
	var fields pageFields
	err := connection.evaluate(ctx, findFieldsScript, &fields)
	return fields, err
}

func waitForChange(ctx context.Context, connection *cdpConnection, before pageFields) error {
	deadline := time.Now().Add(settleLimit)
	for time.Now().Before(deadline) {
		if !pause(ctx, pollInterval) {
			return ctx.Err()
		}
		now, err := readFields(ctx, connection)
		if err != nil {
			continue
		}
		if now.Href != before.Href || now.Password != before.Password || now.Code != before.Code || now.Username != before.Username {
			return pauseOrCancel(ctx)
		}
	}
	return nil
}

func pauseOrCancel(ctx context.Context) error {
	if !pause(ctx, pollInterval) {
		return ctx.Err()
	}
	return nil
}

func finalOutcome(done progress, fields pageFields) string {
	switch {
	case !done.username && !done.password && !done.code:
		return "not signed in: no sign-in fields on this page. Open the sign-in form first, then call sign_in again."
	case fields.Password:
		return "not signed in: the page still asks for the password. Look at the screen; the password may be wrong."
	case fields.Code:
		return "not signed in: the page still asks for a code. Look at the screen."
	case done.username && !done.password:
		return "not signed in: the page did not ask for a password after the username. Look at the screen; it may want a passkey, an email link or a captcha."
	}
	return "signed in"
}

func leftSite(done progress, pageURL string, host string) string {
	if done.password || done.code {
		return "signed in; the page moved on to " + hostOf(pageURL)
	}
	return fmt.Sprintf("stopped: the page is on %s, not %s. Nothing was typed there.", hostOf(pageURL), host)
}

func hostOf(pageURL string) string {
	parsed, err := url.Parse(pageURL)
	if err != nil {
		return "another site"
	}
	return parsed.Hostname()
}

func pause(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
