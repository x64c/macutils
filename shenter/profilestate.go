package main

// profileState is a single read of one profile: everything the rest of the
// program needs about it, gathered in one pass so that no caller has to read
// the same preferences twice.
type profileState struct {
	// name is the profile (theme) this describes.
	name string
	// exists is false when the profile is not present in preferences at all.
	exists bool
	// hasDict records whether a keyMapBoundKeys dict was already there, which
	// decides between plutil's -insert and -replace on write.
	hasDict bool
	// bound is the profile's key bindings, empty when there are none.
	bound map[string]string
	// meta is useOptionAsMetaKey, empty when unset or unreadable.
	meta string
}

// inspect reads one profile from an already-exported domain file.
func inspect(path, profile string) (profileState, error) {
	state := profileState{name: profile, bound: map[string]string{}}

	if !profileExists(path, profile) {
		return state, nil
	}
	state.exists = true

	bound, hasDict, err := readBound(path, profile)
	if err != nil {
		return state, err
	}
	state.bound, state.hasDict = bound, hasDict

	// Absent or unreadable is not an error here; it is simply not reported.
	if meta, err := readPref(path, profile, metaPref); err == nil {
		state.meta = meta
	}
	return state, nil
}

// settled reports whether the profile already holds the state being asked for.
func (s profileState) settled(revert bool) bool {
	current, present := s.bound[boundKey]

	if revert {
		step("state: %s present=%v, want absent", boundKey, present)
		return !present
	}
	step("state: %s present=%v matches=%v", boundKey, present, current == shiftEnterValue)
	return current == shiftEnterValue
}
