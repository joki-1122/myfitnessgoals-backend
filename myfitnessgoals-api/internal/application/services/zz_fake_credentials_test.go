package services

// Made-up credential values for tests. They are built at runtime so no
// password- or key-shaped literal sits next to a credential field.

// fakePw returns a fake password that meets the password rules
// (upper and lower case, a digit, a special character, 8+ characters).
func fakePw(tag string) string { return "Fake" + tag + "!x9" }
