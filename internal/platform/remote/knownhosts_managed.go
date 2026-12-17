package remote

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/crypto/ssh/knownhosts"
)

// recordableHost is the host field known_hosts may carry for an address: OpenSSH
// never writes an IPv6 zone, and a field with whitespace, a control character or a
// pattern or list delimiter would be read back as something else than the address.
func recordableHost(address string) (string, bool) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		host, port = address, ""
	}
	if zone := strings.IndexByte(host, '%'); zone >= 0 {
		host = host[:zone]
	}
	if host == "" || strings.ContainsFunc(host, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(`,|*?!@"'#\[]`, r)
	}) {
		return "", false
	}
	if port == "" {
		return knownhosts.Normalize(host), true
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", false
	}
	return knownhosts.Normalize(net.JoinHostPort(host, port)), true
}

// recordableHosts keeps the addresses known_hosts can carry, once each.
func recordableHosts(addresses ...string) []string {
	var out []string
	for _, address := range addresses {
		host, ok := recordableHost(address)
		if !ok {
			continue
		}
		seen := false
		for _, have := range out {
			seen = seen || have == host
		}
		if !seen {
			out = append(out, host)
		}
	}
	return out
}

// unreadableKnownHostsLines reports the 1-based numbers of the lines in data
// that known_hosts' parser refuses, blank lines and comments aside. Each line
// is checked with the parser knownhosts.New uses rather than a second
// parser's idea of a valid line.
func unreadableKnownHostsLines(data []byte) ([]int, error) {
	f, err := os.CreateTemp("", "known_hosts.line-*")
	if err != nil {
		return nil, err
	}
	name := f.Name()
	defer os.Remove(name)
	if err := f.Close(); err != nil {
		return nil, err
	}
	var out []int
	for i, raw := range bytes.Split(data, []byte("\n")) {
		text := bytes.TrimSpace(raw)
		if len(text) == 0 || text[0] == '#' {
			continue
		}
		if err := os.WriteFile(name, append(append([]byte(nil), text...), '\n'), 0o600); err != nil {
			return nil, err
		}
		if _, err := knownhosts.New(name); err != nil {
			out = append(out, i+1)
		}
	}
	return out, nil
}

// tolerantManagedFiles answers the managed file's unreadable lines with a
// repaired copy, blanking them in place so every line keeps its number, and
// returns the numbers it skipped. An unreadable marker line (@revoked,
// @cert-authority) fails the load, as losing it could turn a refusal into trust.
func tolerantManagedFiles(files []string, managed string) (repaired []string, skipped []int, cleanup func(), changed bool, err error) {
	data, err := os.ReadFile(managed)
	if err != nil {
		return nil, nil, nil, false, err
	}
	unreadable, err := unreadableKnownHostsLines(data)
	if err != nil {
		return nil, nil, nil, false, err
	}
	if len(unreadable) == 0 {
		return nil, nil, nil, false, nil
	}
	lines := bytes.Split(data, []byte("\n"))
	for _, line := range unreadable {
		if text := bytes.TrimSpace(lines[line-1]); text[0] == '@' {
			return nil, nil, nil, false, fmt.Errorf("knownhosts: %s:%d: unreadable marker line", managed, line)
		}
		lines[line-1] = nil
		skipped = append(skipped, line)
	}
	dir := filepath.Dir(managed)
	f, err := os.CreateTemp(dir, filepath.Base(managed)+".repaired-*")
	if err != nil {
		return nil, nil, nil, false, err
	}
	cleanup = func() { _ = os.Remove(f.Name()) }
	if _, err := f.Write(bytes.Join(lines, []byte("\n"))); err != nil {
		_ = f.Close()
		cleanup()
		return nil, nil, nil, false, err
	}
	if err := f.Close(); err != nil {
		cleanup()
		return nil, nil, nil, false, err
	}
	for _, file := range files {
		if file == managed {
			file = f.Name()
		}
		repaired = append(repaired, file)
	}
	return repaired, skipped, cleanup, true, nil
}

// remapKnownHostsFile points a lookup answer at the file the user has rather than
// the repaired copy the lookup ran against; line numbers are the same by construction.
func remapKnownHostsFile(err error, from, to string) error {
	var ke *knownhosts.KeyError
	if errors.As(err, &ke) {
		for i := range ke.Want {
			if ke.Want[i].Filename == from {
				ke.Want[i].Filename = to
			}
		}
	}
	return err
}

func warnSkippedKnownHostsLines(managed string, skipped []int) {
	for _, line := range skipped {
		slog.Warn("remote: ignoring an unreadable known_hosts line; its host will be asked about again",
			"file", managed, "line", line)
	}
}

// endsInNewline reports that the file is empty or its last byte is a newline, so
// a record appended to it starts a line of its own.
func endsInNewline(f *os.File) (bool, error) {
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return true, err
	}
	var last [1]byte
	if _, err := f.ReadAt(last[:], info.Size()-1); err != nil {
		return false, fmt.Errorf("read known_hosts tail: %w", err)
	}
	return last[0] == '\n', nil
}
