package obey

import "strconv"

const (
	minContextKey      = "session_min_context"
	minContextProtocol = "obey.session.min_context"
)

// appendMinContext adds --min-context only when a minimum is set, so argv for
// sessions that do not use it is unchanged.
func appendMinContext(args []string, tokens int) []string {
	if tokens > 0 {
		return append(args, "--min-context", strconv.Itoa(tokens))
	}
	return args
}
