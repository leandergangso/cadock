package security

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"log"
	"os"
	"path/filepath"
)

var (
	PrivateKey *ecdsa.PrivateKey = &ecdsa.PrivateKey{}
	PublicKey  *ecdsa.PublicKey  = &ecdsa.PublicKey{}
)

var privatePemFile = ""

func MustInitPrivateKey(filePath string) {
	privatePemFile = filepath.Join(filePath, "private.pem")
	if _, err := os.Stat(privatePemFile); err == nil {
		readPrivatePemFile()
	} else if os.IsNotExist(err) {
		createPrivateKey()
	} else {
		log.Fatalf("error checking file status: %v", err)
	}
}

func createPrivateKey() {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatalf("failed to generate private key.")
	}
	privateKeyByte, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		log.Fatalf("failed to marshal ECP private key.")
	}
	privateKeyPem := &pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: privateKeyByte,
	}
	f, err := os.Create(privatePemFile)
	if err != nil {
		log.Fatalf("failed to create file: %v", privatePemFile)
	}
	defer f.Close()
	err = pem.Encode(f, privateKeyPem)
	if err != nil {
		log.Fatalf("failed to encode pem into file: %v", privatePemFile)
	}
	PrivateKey = privateKey
	PublicKey = &privateKey.PublicKey
}

func readPrivatePemFile() {
	privateByte, err := os.ReadFile(privatePemFile)
	if err != nil {
		log.Fatalf("failed to read file %s: %v", privatePemFile, err)
	}
	block, _ := pem.Decode(privateByte)
	if block == nil {
		log.Fatalf("decoded byte block was nil")
	}
	privateKey, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		log.Fatalf("failed to parse private key: %v", err)
	}
	PrivateKey = privateKey
	PublicKey = &privateKey.PublicKey
}
