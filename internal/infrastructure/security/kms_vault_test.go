package security_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/infrastructure/security"
)

func TestVaultKMSAdapter_EncryptDecrypt(t *testing.T) {
	ctx := context.Background()
	kms, err := security.NewVaultKMSAdapter()
	require.NoError(t, err)

	sensitiveData := []byte("079094001234") // Số CCCD / Passport nhạy cảm

	// Mã hóa cấp cột
	ciphertext, version, err := kms.EncryptField(ctx, sensitiveData)
	require.NoError(t, err)
	assert.Equal(t, 1, version)
	assert.NotEqual(t, sensitiveData, ciphertext)
	assert.Greater(t, len(ciphertext), len(sensitiveData)) // Bao gồm 12-byte nonce + 16-byte tag

	// Giải mã
	decrypted, err := kms.DecryptField(ctx, ciphertext, version)
	require.NoError(t, err)
	assert.Equal(t, string(sensitiveData), string(decrypted))
}

func TestVaultKMSAdapter_KeyRotation(t *testing.T) {
	ctx := context.Background()
	kms, err := security.NewVaultKMSAdapter()
	require.NoError(t, err)

	// 1. Mã hóa bản ghi 1 với KEK v1
	dataV1 := []byte("TRADING_PIN_998822")
	ciphertextV1, versionV1, err := kms.EncryptField(ctx, dataV1)
	require.NoError(t, err)
	assert.Equal(t, 1, versionV1)

	// 2. Thực hiện Xoay Khóa Master Key (Rotate KEK to v2)
	newVersion, err := kms.RotateMasterKey(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, newVersion)
	assert.Equal(t, 2, kms.ActiveKeyVersion(ctx))

	// 3. Mã hóa bản ghi 2 với KEK v2
	dataV2 := []byte("TWO_FACTOR_SECRET_JBSWY3DPEHPK3PXP")
	ciphertextV2, versionV2, err := kms.EncryptField(ctx, dataV2)
	require.NoError(t, err)
	assert.Equal(t, 2, versionV2)

	// 4. Kiểm tra: Bản ghi cũ (v1) VẪN GIẢI MÃ THÀNH CÔNG mà không cần re-encrypt CSDL
	decryptedV1, err := kms.DecryptField(ctx, ciphertextV1, versionV1)
	require.NoError(t, err)
	assert.Equal(t, string(dataV1), string(decryptedV1))

	// 5. Bản ghi mới (v2) giải mã thành công
	decryptedV2, err := kms.DecryptField(ctx, ciphertextV2, versionV2)
	require.NoError(t, err)
	assert.Equal(t, string(dataV2), string(decryptedV2))

	// 6. Phiên bản khóa không tồn tại trả về lỗi
	_, err = kms.DecryptField(ctx, ciphertextV1, 999)
	assert.ErrorIs(t, err, security.ErrKeyVersionNotFound)
}

func TestVaultKMSAdapter_TamperedCiphertext(t *testing.T) {
	ctx := context.Background()
	kms, err := security.NewVaultKMSAdapter()
	require.NoError(t, err)

	data := []byte("BANK_ACCOUNT_9988776655")
	ciphertext, version, err := kms.EncryptField(ctx, data)
	require.NoError(t, err)

	// Giả lập can thiệp vào ciphertext (sửa đổi 1 byte)
	tampered := make([]byte, len(ciphertext))
	copy(tampered, ciphertext)
	tampered[len(tampered)-1] ^= 0xFF

	// Giải mã thất bại do sai Authentication Tag (GCM integrity failure)
	_, err = kms.DecryptField(ctx, tampered, version)
	assert.ErrorIs(t, err, security.ErrDecryptionFailed)
}
