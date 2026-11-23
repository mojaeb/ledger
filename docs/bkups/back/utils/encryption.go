package utils

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func ComputeMD5(strs ...string) string {
	str := ""
	for x := range strs {
		str += strs[x]
	}
	hasher := md5.New()
	hasher.Write([]byte(str))
	return fmt.Sprintf(hex.EncodeToString(hasher.Sum(nil)))
}

func NewSHA256(text string, salt string) string {
	//data := []byte(text)
	//hash := sha256.Sum256(data)
	//return hex.EncodeToString( hash[:])
	h := sha256.New()
	h.Write([]byte(text))
	return fmt.Sprintf("%x", h.Sum(nil))
}
