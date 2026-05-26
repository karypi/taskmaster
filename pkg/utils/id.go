package utils

import (
	"crypto/rand"
	"encoding/binary"
	"time"
)

func GenerateID() int {
	b := make([]byte, 4) // 4字节 = 32位整数
	rand.Read(b)
	return int(binary.BigEndian.Uint32(b)) + int(time.Now().UnixNano()%1000) // 加上当前时间戳，增加唯一性
}
