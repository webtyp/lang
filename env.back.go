//go:build !wasm

package lang

import (
	"os"
)

// systemLangs reads the system's languages from the environment, in order.
func systemLangs() []lang {
	return parseLangs(
		os.Getenv("LANG"),
		os.Getenv("LANGUAGE"),
		os.Getenv("LC_ALL"),
		os.Getenv("LC_MESSAGES"),
	)
}
