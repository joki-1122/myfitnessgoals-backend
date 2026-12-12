package commands

type CreateMessageKeyBackupCommand struct {
	WrappedKey        string
	WrappingAlgorithm string
	KeyVersion        int
}
