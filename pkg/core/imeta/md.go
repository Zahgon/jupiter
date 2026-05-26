package imeta

// MD is a mapping from metadata keys to values. Users should use the following
// two convenience functions New and Pairs to generate MD.
type MD map[string][]string

// New creates an MD from a given key-value map.
//
// Only the following ASCII characters are allowed in keys:
//   - digits: 0-9
//   - uppercase letters: A-Z (normalized to lower)
//   - lowercase letters: a-z
//   - special characters: -_.
//
// Uppercase letters are automatically converted to lowercase.
//
// Keys beginning with "grpc-" are reserved for grpc-internal use only and may
// result in errors if set in metadata.
func New(m map[string]string) MD { _ = "STUB: not implemented"; return *new(MD) }

// Pairs returns an MD formed by the mapping of key, value ...
// Pairs panics if len(kv) is odd.
//
// Only the following ASCII characters are allowed in keys:
//   - digits: 0-9
//   - uppercase letters: A-Z (normalized to lower)
//   - lowercase letters: a-z
//   - special characters: -_.
//
// Uppercase letters are automatically converted to lowercase.
//
// Keys beginning with "grpc-" are reserved for grpc-internal use only and may
// result in errors if set in metadata.
func Pairs(kv ...string) MD { _ = "STUB: not implemented"; return *new(MD) }

// Len returns the number of items in md.
func (md MD) Len() int {
	_ = "STUB: not implemented"

	// Copy returns a copy of md.
	return 0
}

func (md MD) Copy() MD {
	_ = "STUB: not implemented"

	// Get obtains the values for a given key.
	return *new(MD)
}

func (md MD) Get(k string) []string { _ = "STUB: not implemented"; return nil }

// Set sets the value of a given key with a slice of values.
func (md MD) Set(k string, vals ...string) { _ = "STUB: not implemented"; return }

// Append adds the values to key k, not overwriting what was already stored at that key.
func (md MD) Append(k string, vals ...string) { _ = "STUB: not implemented"; return }

// IsShadow MD中是否包含压测标记
func (md MD) IsShadow() bool { _ = "STUB: not implemented"; return false }

// Join joins any number of mds into a single MD.
// The order of values for each key is determined by the order in which
// the mds containing those values are presented to Join.
func Join(mds ...MD) MD { _ = "STUB: not implemented"; return *new(MD) }
