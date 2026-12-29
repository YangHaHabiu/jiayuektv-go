package access

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"path/filepath"
)

const revealKeyFile = ".client-access-key"

// Reveal decrypts the saved copy for an authenticated administrator.
func (g *Gate) Reveal(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	verifier, sealed := g.password, g.reveal
	g.mu.Unlock()
	if sealed == "" {
		respond(w, http.StatusConflict, map[string]string{"error": "请重新保存一次访问密码后再查看"})
		return
	}
	password, err := g.decryptPassword(verifier, sealed)
	if err != nil {
		respond(w, http.StatusConflict, map[string]string{"error": "无法读取已保存的密码，请重新输入并保存"})
		return
	}
	respond(w, http.StatusOK, map[string]string{"password": password})
}

func (g *Gate) encryptPassword(password, verifier string) (string, error) {
	aead, err := g.passwordCipher(true)
	if err != nil {
		return "", err
	}
	return base64.RawStdEncoding.EncodeToString(aead.Seal(nil, nil, []byte(password), []byte(verifier))), nil
}

func (g *Gate) decryptPassword(verifier, sealed string) (string, error) {
	aead, err := g.passwordCipher(false)
	if err != nil {
		return "", err
	}
	data, err := base64.RawStdEncoding.DecodeString(sealed)
	if err != nil {
		return "", err
	}
	password, err := aead.Open(nil, nil, data, []byte(verifier))
	return string(password), err
}

func (g *Gate) passwordCipher(create bool) (cipher.AEAD, error) {
	file := filepath.Join(g.dataDir, revealKeyFile)
	key, err := os.ReadFile(file)
	if create && errors.Is(err, os.ErrNotExist) {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		f, openErr := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(openErr, os.ErrExist) {
			key, err = os.ReadFile(file)
		} else if openErr != nil {
			return nil, openErr
		} else {
			_, writeErr := f.Write(key)
			err = errors.Join(writeErr, f.Close())
			if err != nil {
				_ = os.Remove(file)
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("invalid client access key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
