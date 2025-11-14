// Package encryption provides end-to-end encryption for agent communications
package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
)

type Manager struct {
	symmetricKey []byte
	rsaPrivKey   *rsa.PrivateKey
	rsaPubKey    *rsa.PublicKey
}

func NewManager(keyHex string) *Manager {
	symmetricKey := make([]byte, 32)
	rand.Read(symmetricKey)

	privKey, _ := rsa.GenerateKey(rand.Reader, 4096)

	return &Manager{
		symmetricKey: symmetricKey,
		rsaPrivKey:   privKey,
		rsaPubKey:    &privKey.PublicKey,
	}
}

func (m *Manager) EncryptAES(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.symmetricKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

func (m *Manager) DecryptAES(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.symmetricKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return plaintext, nil
}

func (m *Manager) EncryptRSA(plaintext []byte) ([]byte, error) {
	ciphertext, err := rsa.EncryptOAEP(
		sha256.New(),
		rand.Reader,
		m.rsaPubKey,
		plaintext,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("RSA encryption failed: %w", err)
	}

	return ciphertext, nil
}

func (m *Manager) DecryptRSA(ciphertext []byte) ([]byte, error) {
	plaintext, err := rsa.DecryptOAEP(
		sha256.New(),
		rand.Reader,
		m.rsaPrivKey,
		ciphertext,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("RSA decryption failed: %w", err)
	}

	return plaintext, nil
}

func (m *Manager) GetPublicKeyPEM() (string, error) {
	pubKeyBytes, err := x509.MarshalPKIXPublicKey(m.rsaPubKey)
	if err != nil {
		return "", fmt.Errorf("failed to marshal public key: %w", err)
	}

	pubKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: pubKeyBytes,
	})

	return string(pubKeyPEM), nil
}

func (m *Manager) SetServerPublicKey(pemData string) error {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return fmt.Errorf("failed to decode PEM block")
	}

	pubKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaPubKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("not an RSA public key")
	}

	m.rsaPubKey = rsaPubKey
	return nil
}

func (m *Manager) GenerateSessionKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("failed to generate session key: %w", err)
	}

	m.symmetricKey = key
	return key, nil
}

func HashData(data []byte) []byte {
	hash := sha256.Sum256(data)
	return hash[:]
}

func VerifyHash(data []byte, expectedHash []byte) bool {
	actualHash := HashData(data)
	
	if len(actualHash) != len(expectedHash) {
		return false
	}

	for i := range actualHash {
		if actualHash[i] != expectedHash[i] {
			return false
		}
	}

	return true
}
