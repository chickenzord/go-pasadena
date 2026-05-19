package pasadena

import (
	"time"
)

// WIBTime is a wrapper around time.Time to provide a specific time zone if not specified (07:00 UTC+7)
// with format 2006-01-02T15:04:05
type WIBTime time.Time

func (t WIBTime) UnmarshalJSON(data []byte) error {
	// parse with format 2006-01-02T15:04:05
	parsedTime, err := time.Parse(`"2006-01-02T15:04:05"`, string(data))
	if err != nil {
		return err
	}
	*t = WIBTime(parsedTime)
	return nil
}

type Stock struct {
	ID   int    `json:"Id"`
	Code string `json:"Code"`
	Name string `json:"Name"`

	LastData struct {
		ClosingPrice float64  `json:"AdjustedClosingPrice"`
		OpenPrice    float64  `json:"AdjustedOpenPrice"`
		HighPrice    float64  `json:"AdjustedHighPrice"`
		LowPrice     float64  `json:"AdjustedLowPrice"`
		Volume       float64  `json:"Volume"`
		Value        float64  `json:"Value"`
		Frequency    float64  `json:"Frequency"`
		Date         *WIBTime `json:"Date"`
	} `json:"LastData"`
}
