package secrets

import (
	"fmt"
	"os/exec"
	"strings"
)

const Service = "wealthsimple-cli"

type Store interface {
	Get(account string) (string, bool, error)
	Set(account, value string) error
	Delete(account string) error
}

type Keychain struct {
	Service string
}

func NewKeychain() Keychain {
	return Keychain{Service: Service}
}

func (k Keychain) service() string {
	if k.Service == "" {
		return Service
	}
	return k.Service
}

func (k Keychain) Get(account string) (string, bool, error) {
	out, err := exec.Command("/usr/bin/security", "find-generic-password", "-s", k.service(), "-a", account, "-w").CombinedOutput()
	if err != nil {
		text := string(out)
		if strings.Contains(text, "could not be found") || strings.Contains(text, "The specified item could not be found") {
			return "", false, nil
		}
		return "", false, fmt.Errorf("read %s from macOS Keychain: %s", account, strings.TrimSpace(text))
	}
	return strings.TrimRight(string(out), "\n"), true, nil
}

func (k Keychain) Set(account, value string) error {
	if err := exec.Command("/usr/bin/security", "add-generic-password", "-U", "-s", k.service(), "-a", account, "-w", value).Run(); err != nil {
		return fmt.Errorf("store %s in macOS Keychain: %w", account, err)
	}
	return nil
}

func (k Keychain) Delete(account string) error {
	_ = exec.Command("/usr/bin/security", "delete-generic-password", "-s", k.service(), "-a", account).Run()
	return nil
}
