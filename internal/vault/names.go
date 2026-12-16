package vault

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
)

const (
	maxFields     = 20
	maxValueBytes = 64 << 10
)

var (
	secretNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	envNamePattern    = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
	reservedFields    = map[string]bool{
		api.SecretFieldSite:     true,
		api.SecretFieldUser:     true,
		api.SecretFieldPassword: true,
		api.SecretFieldTOTP:     true,
	}
)

func isReserved(field string) bool {
	return reservedFields[field]
}

func checkName(name string) error {
	if len(name) > 64 || !secretNamePattern.MatchString(name) {
		return problem.New("Name the secret with lowercase letters, digits and dashes, like x-com or aws-prod.")
	}
	return nil
}

func checkFieldNames(fields []api.SecretField) error {
	if len(fields) == 0 {
		return problem.New("A secret needs at least one field.")
	}
	if len(fields) > maxFields {
		return problem.New(fmt.Sprintf("A secret holds at most %d fields.", maxFields))
	}
	seen := map[string]bool{}
	for _, field := range fields {
		if seen[field.Name] {
			return problem.New("The field " + field.Name + " is there twice.")
		}
		seen[field.Name] = true
		if err := checkFieldName(field); err != nil {
			return err
		}
	}
	return nil
}

func checkFieldName(field api.SecretField) error {
	if isReserved(field.Name) {
		if field.File {
			return problem.New("The field " + field.Name + " can't be a file.")
		}
		return nil
	}
	if !envNamePattern.MatchString(field.Name) {
		return problem.New("The field " + field.Name + " needs an env var name like GH_TOKEN, or one of site, username, password, totp.")
	}
	return nil
}

func checkValue(name string, value string) error {
	if len(value) > maxValueBytes {
		return problem.New("The field " + name + " is longer than 64 KB.")
	}
	if strings.ContainsRune(value, 0) {
		return problem.New("The field " + name + " has a NUL character.")
	}
	if name == api.SecretFieldSite {
		return checkSite(value)
	}
	if name == api.SecretFieldTOTP && value != "" {
		if _, err := totpSeed(value); err != nil {
			return problem.New("The totp field needs the setup key (base32) or an otpauth:// link.")
		}
	}
	return nil
}

func checkSite(site string) error {
	parsed, err := url.Parse(site)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" {
		return problem.New("The site field needs the site's address, like https://x.com.")
	}
	return nil
}
