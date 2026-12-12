package objectstorage

// Made-up credential values for tests. They are built at runtime so no
// password- or key-shaped literal sits next to a credential field.

// fakeKey returns a fake, obviously non-functional key or secret.
func fakeKey(tag string) string { return "fake-" + tag }
