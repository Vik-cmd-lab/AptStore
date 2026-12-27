// Package apt — обёртка над системными командами dpkg/apt.
package apt

import (
	"os/exec"
	"strings"
)

// Package — то, что нам нужно знать о пакете.
type Package struct {
	Name      string
	Installed bool
}

// ListInstalled возвращает список установленных пакетов.
func ListInstalled() ([]Package, error) {
	out, err := exec.Command(
		"dpkg-query", "-W", "-f=${Package}\n",
	).Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")

	result := make([]Package, 0, len(lines))
	for _, name := range lines {
		if name == "" {
			continue
		}
		result = append(result, Package{Name: name, Installed: true})
	}
	return result, nil
}
