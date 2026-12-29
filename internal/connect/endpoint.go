package connect

import "errors"

// PreferPublic returns the first public endpoint, or the first private one if
// none is public. isPublic / isPrivate classify each endpoint.
//
// The selection is not overridable: when a public endpoint exists it is always
// chosen, even if only the private one is reachable (e.g. a public endpoint
// fenced off by an ACL). A caller that needs the user to force the private
// endpoint must expose its own flag and not rely on this helper.
func PreferPublic[E any](endpoints []E, isPublic, isPrivate func(E) bool) (E, error) {
	var zero E

	for _, e := range endpoints {
		if isPublic(e) {
			return e, nil
		}
	}
	for _, e := range endpoints {
		if isPrivate(e) {
			return e, nil
		}
	}

	return zero, errors.New("no endpoint found")
}
