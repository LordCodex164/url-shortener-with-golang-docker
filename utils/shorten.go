package utils

import (
	"encoding/base64"
	"fmt"
	"time"
)

func GetShortCode () string {
	fmt.Println("Shortening URL")

	ts := time.Now().UnixNano()

	fmt.Println("TimeStamp: ", ts)

	ts_byte_slice := []byte(fmt.Sprintf("%d", ts))

	fmt.Println("ts_byte_slice", ts_byte_slice)

	key := base64.StdEncoding.EncodeToString(ts_byte_slice)

	fmt.Println("key", key)
	// We remove the last two chars since they are usuall always equal signs (==)
    key = key[:len(key)-2]
    // // We return the last chars after 16 chars, these are almost always different
    return key[16:]

}