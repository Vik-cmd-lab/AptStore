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

// isInstalled проверяет, установлен ли конкретный пакет.
// dpkg-query возвращает ошибку, если пакета конкретный
func IsInstalled(name string) bool {
	err := exec.Command("dpkg-query", "-W", "-f=${status}", name).Run()
	return err == nil
}

// info возвращает описание пакета (вывод apt-cache show).
// Если show нечего не показал, пробуем policy - для виртуальных пакетов.

func Info(name string) (string, error) {
	out, err := exec.Command("apt-cache", "show", name).Output()
	if err != nil || len(out) == 0 {
		out, err = exec.Command("apt-cache", "policy", name).Output()
	}

	if err != nil {
		return "", err
	}

	// ограничиываем вывод 60 строками что бы не грузить viewport.
	lines := strings.Split(string(out), "\n")
	if len(lines) > 60 {
		lines = lines[:60]
	}
	return strings.Join(lines, "\n"), nil
}

func InstallCmd(name string) *exec.Cmd {
	return exec.Command("sudo", "apt", "install", "-y", name)
}

func RemoveCmd(name string) *exec.Cmd {
	return exec.Command("sudo", "apt", "remove", "-y", name)
}
