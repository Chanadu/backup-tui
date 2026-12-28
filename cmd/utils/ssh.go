package utils

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/skeema/knownhosts"
	"golang.org/x/crypto/ssh"
)

// DialSSH connects to the remote server with host key verification
func DialSSH(user, server, password string) (*ssh.Client, error) {
	return dialSSH(user, net.JoinHostPort(server, "22"), password)
}

func dialSSH(user, address, password string) (*ssh.Client, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting home directory for SSH: %w", err)
	}

	knownHostsPath := filepath.Join(homeDir, ".ssh", "known_hosts")
	hostKeys, err := knownhosts.NewDB(knownHostsPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("SSH known_hosts file missing at %s (verify the server fingerprint with ssh first)", knownHostsPath)
		}
		return nil, fmt.Errorf("loading SSH known_hosts file: %w", err)
	}

	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback:   hostKeys.HostKeyCallback(),
		HostKeyAlgorithms: hostKeys.HostKeyAlgorithms(address),
		Timeout:           5 * time.Second,
	}

	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		if knownhosts.IsHostUnknown(err) {
			return nil, fmt.Errorf("SSH host key for %s is unknown (verify the server fingerprint with ssh first)", address)
		}
		if knownhosts.IsHostKeyChanged(err) {
			return nil, fmt.Errorf("SSH host key for %s changed (verify the new fingerprint before updating known_hosts)", address)
		}
		return nil, err
	}
	return client, nil
}
