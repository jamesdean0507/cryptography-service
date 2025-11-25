/*
main.go
v0.1.0
12/15/23

This is a standalone service to backup files from S3.
Please update the placeholder variables
*/
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"

	"github.com/btcsuite/btcutil/base58"
	"github.com/sirupsen/logrus"
	"pentaprivacylock.com/crypto"
	"pentaprivacylock.com/database"
)

type Keypair struct {
	DigitalId       string `json:"digital_id"`
	Curve           string `json:"curve"`
	PublicKey       string `json:"public_key"`
	PrivateKey      string `json:"private_key"`
	ParentPublicKey string `json:"parent_public_key"`
	ParentSignature string `json:"parent_signature"`
}

func main() {
	bucket := os.Getenv("S3_BUCKET")

	logrus.Infof("ATTEMPTING: to get cipher")
	cipher, err := getCipher()
	if err != nil {
		logrus.Infof("Failed to get aes key: %s", err)
	}

	// Create S3 client
	logrus.Infof("ATTEMPTING: to set up s3")
	s3Client, err := database.NewS3Client()
	if err != nil {
		logrus.Infof("Error creating S3 client: %s", err)
	}

	// Retrieve all files
	logrus.Infof("ATTEMPTING: to retrieve all filenames")
	files, err := s3Client.ListFiles(bucket)
	if err != nil {
		logrus.Infof("Error Listing files: %s", err)
	}

	// Iterate files and write to local disc
	logrus.Infof("ATTEMPTING: to enter loop")
	for _, file := range files {
		// Download file
		logrus.Infof("ATTEMPTING: to download file")
		reader, err := s3Client.DownloadFile(bucket, file)
		if err != nil {
			logrus.Infof("Error downloading files: %s", err)
		}

		// Sream byte reader
		logrus.Infof("ATTEMPTING: to stream in file %s", file)
		buf := new(bytes.Buffer)
		_, err = buf.ReadFrom(reader)
		if err != nil {
			logrus.Infof("Error reading file data: %s", err)
		}

		// Decrypt the file
		logrus.Infof("ATTEMPTING: to decrypt file %s", file)
		data, err := crypto.DecryptData(string(buf.Bytes()), cipher)
		if err != nil {
			logrus.Infof("Error Decrypting data: %s", err)
		}

		// Unmarshal the bytes into a keypair struct
		logrus.Infof("ATTEMPTING: to unmarshal file %s", file)
		var kp Keypair
		err = json.Unmarshal(data, &kp)
		if err != nil {
			logrus.Infof("Error Unmarshaling KP: %s", err)
		}

		// Convert hex string to base 58
		logrus.Infof("ATTEMPTING: to decode (hex->[]byte) public key %s for %s", kp.PublicKey, file)
		pub_key, err := hex.DecodeString(kp.PublicKey)
		if err != nil {
			logrus.Infof("Error Decoding KP - Public: %s", err)
			logrus.Infof("This is probably b58: %s", kp.PublicKey)
		}
		if err == nil {
			logrus.Infof("%s is hex, converting to b58", file)
			kp.PublicKey = base58.Encode(pub_key)
			logrus.Infof("Result: %s", kp.PublicKey)
		}

		// Convert hex string to base 58
		logrus.Infof("ATTEMPTING: to decode (hex->[]byte) private key %s for %s", kp.PrivateKey, file)
		private_key, err := hex.DecodeString(kp.PrivateKey)
		if err != nil {
			logrus.Infof("Error Decoding KP - Private: %s", err)
			logrus.Infof("This is probably b58: %s", kp.PrivateKey)
		}
		if err == nil {
			logrus.Infof("%s is hex, converting to b58", file)
			scalar := private_key[:32]
			kp.PrivateKey = base58.Encode(scalar)
			logrus.Infof("Result: %s", kp.PrivateKey)
		}

		// Convert hex string to base 58
		logrus.Infof("ATTEMPTING: to decode (hex->[]byte) parent key %s for %s", kp.ParentPublicKey, file)
		parent_pub_key, err := hex.DecodeString(kp.ParentPublicKey)
		if err != nil {
			logrus.Infof("Error Decoding KP - Parent: %s", err)
			logrus.Infof("This is probably b58: %s", kp.ParentPublicKey)
		}
		if err == nil {
			logrus.Infof("%s is hex, converting to b58", file)
			kp.ParentPublicKey = base58.Encode(parent_pub_key)
			logrus.Infof("Result: %s", kp.ParentPublicKey)
		}

		// Marshal the keypair struct into bytes
		keypair_bytes, err := json.Marshal(kp)
		if err != nil {
			logrus.Infof("Error Decoding KP - Public: %s", err)
		}
		logrus.Infof("Result: %s", string(keypair_bytes))

		// Encrypt the keypair bytes
		encrypted, err := crypto.EncryptData(keypair_bytes, cipher)
		if err != nil {
			logrus.Infof("Error Encrypting KP : %s", err)
		}

		err = s3Client.UpdateDocumentOnS3(bucket, file, encrypted)
		if err != nil {
			logrus.Infof("Error uploading file: %s", err)
		}
	}
}

func getCipher() (string, error) {
	s3Client, err := database.NewS3Client()
	if err != nil {
		log.Fatalf("Error creating S3 client: %s", err)
		return "", err
	}

	reader, err := s3Client.DownloadFile(os.Getenv("ENCRYPTION_BUCKET"), os.Getenv("CIPHER_PATH"))
	if err != nil {
		log.Fatalf("Error downloading cipher: %s", err)
		return "", err
	}

	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(reader)
	if err != nil {
		log.Fatalf("Error reading file data: %s", err)
		return "", err
	}

	// Convert the buffer into a string
	data := buf.String()

	return data, nil
}
