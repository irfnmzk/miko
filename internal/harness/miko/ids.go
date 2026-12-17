package miko

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
)

const sessionIDPrefix = "miko-"

func randomHex(length int) string {
	buffer := make([]byte, length)
	rand.Read(buffer)
	return hex.EncodeToString(buffer)
}

func newSessionID() string {
	return sessionIDPrefix + randomHex(12)
}

func generatedCallID(position int) string {
	return "call_" + randomHex(6) + "_" + strconv.Itoa(position)
}
