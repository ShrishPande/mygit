package objects

import  "encoding/hex" 

func HexToBytes(hash string) ([]byte, error) {
	return hex.DecodeString(hash)
}