package timegetter

import (
	"time"

	"github.com/beevik/ntp"
)

func GetTime() (*time.Time, error) {
	time, err := ntp.Time("pool.ntp.org")
	if err != nil {
		return nil, err
	}

	return &time, nil
}
