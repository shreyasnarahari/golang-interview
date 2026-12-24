package exercises

// ZeroCopyStringToBytes returns a slice that shares the memory of s, without
// copying. Its length and capacity are len(s). Strings are immutable, so nobody
// may ever write to the result.
func ZeroCopyStringToBytes(s string) []byte {
	panic("TODO: implement ZeroCopyStringToBytes")
}

// GetStructFieldTag returns the json tag of the named field. structObj is a
// struct or a pointer to one, which may be nil. The result is "" if the struct has
// no such field or the field has no json tag.
func GetStructFieldTag(structObj any, fieldName string) string {
	panic("TODO: implement GetStructFieldTag")
}
