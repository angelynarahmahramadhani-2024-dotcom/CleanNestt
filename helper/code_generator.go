package helper

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

// GenerateOrderCode membuat kode pelacakan unik berformat CN-YYYYMMDDHHMM-XXXX.
func GenerateOrderCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	num := int64(1000)
	if err == nil {
		num += n.Int64()
	}
	return fmt.Sprintf("CN-%s-%04d", time.Now().Format("200601021504"), num)
}
