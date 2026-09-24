package security

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"sync"

	"fcom-trading-platform/internal/domain/port"
)

var (
	ErrInvalidCiphertext = errors.New("invalid ciphertext or corrupted payload")
	ErrKeyVersionNotFound = errors.New("specified KMS key version not found")
	ErrDecryptionFailed  = errors.New("decryption failed: authentication tag mismatch")
)

// VaultKMSAdapter cài đặt port.KMSPort mô phỏng kiến trúc HashiCorp Vault Transit Engine với Envelope Encryption
type VaultKMSAdapter struct {
	mu             sync.RWMutex
	activeVersion  int
	keks           map[int][]byte // KEK (Key Encryption Key) theo phiên bản (1, 2...)
	rawDEK         []byte         // DEK (Data Encryption Key) 256-bit
	encryptedDEKs  map[int][]byte // DEK đã mã hóa bằng KEK tương ứng với từng version
}

var _ port.KMSPort = (*VaultKMSAdapter)(nil)

// NewVaultKMSAdapter khởi tạo KMS Adapter với Master Key (KEK v1) và sinh DEK ban đầu
func NewVaultKMSAdapter() (*VaultKMSAdapter, error) {
	initialKEK := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, initialKEK); err != nil {
		return nil, fmt.Errorf("generate initial KEK: %w", err)
	}

	dek := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return nil, fmt.Errorf("generate initial DEK: %w", err)
	}

	// Mã hóa DEK bằng KEK v1
	encryptedDEKv1, err := encryptAESGCM(initialKEK, dek)
	if err != nil {
		return nil, fmt.Errorf("envelope encrypt DEK with KEK v1: %w", err)
	}

	adapter := &VaultKMSAdapter{
		activeVersion: 1,
		keks: map[int][]byte{
			1: initialKEK,
		},
		rawDEK: dek,
		encryptedDEKs: map[int][]byte{
			1: encryptedDEKv1,
		},
	}

	return adapter, nil
}

// ActiveKeyVersion trả về phiên bản Master Key đang kích hoạt để mã hóa dữ liệu mới
func (k *VaultKMSAdapter) ActiveKeyVersion(ctx context.Context) int {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.activeVersion
}

// EncryptField thực thi mã hóa cấp trường với thuật toán AES-256-GCM (12-byte random nonce)
func (k *VaultKMSAdapter) EncryptField(ctx context.Context, plaintext []byte) ([]byte, int, error) {
	k.mu.RLock()
	version := k.activeVersion
	dek := k.rawDEK
	k.mu.RUnlock()

	ciphertext, err := encryptAESGCM(dek, plaintext)
	if err != nil {
		return nil, 0, fmt.Errorf("encrypt field: %w", err)
	}

	return ciphertext, version, nil
}

// DecryptField thực thi giải mã cấp trường với phiên bản khóa tương ứng
func (k *VaultKMSAdapter) DecryptField(ctx context.Context, ciphertext []byte, keyVersion int) ([]byte, error) {
	k.mu.RLock()
	kek, exists := k.keks[keyVersion]
	encryptedDEK, dekExists := k.encryptedDEKs[keyVersion]
	k.mu.RUnlock()

	if !exists || !dekExists {
		return nil, fmt.Errorf("%w: version %d", ErrKeyVersionNotFound, keyVersion)
	}

	// 1. Giải mã DEK bằng KEK của phiên bản đó (Envelope Decryption)
	dek, err := decryptAESGCM(kek, encryptedDEK)
	if err != nil {
		return nil, fmt.Errorf("unwrap DEK for version %d: %w", keyVersion, err)
	}

	// 2. Giải mã trường dữ liệu bằng DEK
	plaintext, err := decryptAESGCM(dek, ciphertext)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrDecryptionFailed, err.Error())
	}

	return plaintext, nil
}

// RotateMasterKey xoay khóa Master Key (KEK): sinh KEK phiên bản mới và tái mã hóa DEK
// Không cần mã hóa lại hàng triệu dòng bản ghi trong CSDL (Lợi thế cốt lõi của Envelope Encryption)
func (k *VaultKMSAdapter) RotateMasterKey(ctx context.Context) (int, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	newVersion := k.activeVersion + 1
	newKEK := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, newKEK); err != nil {
		return 0, fmt.Errorf("generate rotated KEK v%d: %w", newVersion, err)
	}

	// Tái mã hóa DEK bằng KEK mới
	newEncryptedDEK, err := encryptAESGCM(newKEK, k.rawDEK)
	if err != nil {
		return 0, fmt.Errorf("re-encrypt DEK with new KEK v%d: %w", newVersion, err)
	}

	k.keks[newVersion] = newKEK
	k.encryptedDEKs[newVersion] = newEncryptedDEK
	k.activeVersion = newVersion

	return newVersion, nil
}

// encryptAESGCM hàm helper mã hóa đối xứng AES-256-GCM với 12-byte nonce ngẫu nhiên
func encryptAESGCM(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Ghép nonce (12 bytes) vào đầu ciphertext
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// decryptAESGCM hàm helper giải mã đối xứng AES-256-GCM
func decryptAESGCM(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrInvalidCiphertext
	}

	nonce, actualCiphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, actualCiphertext, nil)
}
