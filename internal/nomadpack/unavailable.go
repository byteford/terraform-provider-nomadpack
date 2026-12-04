package nomadpack

import (
	"errors"
	"strings"
)

// RegistryFetchError is returned when a RegistrySource registry is not in
// nomad-pack's cache and could not be added, so the command that needed it
// never ran.
type RegistryFetchError struct {
	Err error
}

func (e *RegistryFetchError) Error() string { return e.Err.Error() }

func (e *RegistryFetchError) Unwrap() error { return e.Err }

// IsPackUnavailable reports whether err means nomad-pack could not read the
// pack or its var files from where it was told to look: a moved or deleted
// directory, a registry or ref that is gone, or a registry_source that can't
// be fetched. Such a failure says nothing about what is running on the
// cluster, even though some of these messages contain "not found".
//
// The wording matched is that of nomad-pack v0.4.2.
func IsPackUnavailable(err error) bool {
	var fetchErr *RegistryFetchError
	if errors.As(err, &fetchErr) {
		return true
	}
	var cliErr *CLIError
	if !errors.As(err, &cliErr) {
		return false
	}
	out := strings.ToLower(cliErr.Output())
	switch {
	case strings.Contains(out, "failed to find pack"):
		return true // nothing at the pack's location
	case strings.Contains(out, "failed to load pack"):
		return true // the location exists but holds no loadable pack
	case strings.Contains(out, "error loading variable file"):
		return strings.Contains(out, "no such file or directory")
	}
	return false
}
