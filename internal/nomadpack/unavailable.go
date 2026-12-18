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

// IsPackRenderError reports whether err means nomad-pack read the pack but
// could not render it with the variables it was given: a template called
// fail, a variable had a value the template rejects, or a variable was
// passed that the pack does not declare. nomad-pack v0.4.2 prints the first
// two under "Failed To Process Pack" with a "Filename:" context line naming
// the template (PackTemplateError in nomad-pack's internal/pkg/errors); the
// undeclared variable has no Filename line and reads `There is no variable
// named "x"` with an "HCL Range: <value for var x from arguments>" context.
// Other "Failed To Process Pack" failures, such as a Nomad connection
// error, carry neither and are not matched.
//
// During refresh this happens when the pack behind a moving ref (a branch)
// gained a variable that the vars recorded in state do not satisfy, or
// dropped (or never had, after the ref moved) a variable that state still
// sets. Like an unavailable pack, it says nothing about what is running on
// the cluster.
func IsPackRenderError(err error) bool {
	var cliErr *CLIError
	if !errors.As(err, &cliErr) {
		return false
	}
	out := strings.ToLower(cliErr.Output())
	if !strings.Contains(out, "failed to process pack") {
		return false
	}
	return strings.Contains(out, "filename:") ||
		strings.Contains(out, "there is no variable named")
}
