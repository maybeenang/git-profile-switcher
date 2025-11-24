package git

import (
	"os/exec"
	"strings"
)

func GetGlobalIdentity() (string, string, error) {

	// get global git user.name
	cmdName := exec.Command("git", "config", "--global", "user.name")
	outName, err := cmdName.Output()
	if err != nil {
		return "", "", err
	}

	// get global git user.email
	cmdEmail := exec.Command("git", "config", "--global", "user.email")
	outEmail, err := cmdEmail.Output()
	if err != nil {
		return "", "", err
	}

	name := strings.TrimSpace(string(outName))
	email := strings.TrimSpace(string(outEmail))

	return name, email, nil
}

/// get identity from environment variables GIT_AUTHOR_NAME and GIT_AUTHOR_EMAIL
