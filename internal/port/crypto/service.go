package crypto

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) bool
}

type DataEncryptor interface {
	Encrypt(plaintext []byte, key []byte) ([]byte, error)
	Decrypt(ciphertext []byte, key []byte) ([]byte, error)
}
