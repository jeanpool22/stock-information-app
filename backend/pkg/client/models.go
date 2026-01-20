package client

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type ExternalStock struct {
	Ticker     string `json:"ticker"`
	TargetFrom string `json:"target_from"`
	TargetTo   string `json:"target_to"`
	Company    string `json:"company"`
	Action     string `json:"action"`
	Brokerage  string `json:"brokerage"`
	RatingFrom string `json:"rating_from"`
	RatingTo   string `json:"rating_to"`
	Time       string `json:"time"`
}

type ExternalAPIResponse struct {
	Items    []ExternalStock `json:"items"`
	NextPage string          `json:"next_page"`
}

func ParsePrice(priceStr string) (float64, error) {
	if priceStr == "" {
		return 0, nil
	}

	cleaned := strings.TrimSpace(strings.TrimPrefix(priceStr, "$"))
	cleaned = strings.ReplaceAll(cleaned, ",", "")

	price, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse price '%s': %w", priceStr, err)
	}

	return price, nil
}

func ParseTime(timeStr string) (time.Time, error) {
	if timeStr == "" {
		return time.Time{}, fmt.Errorf("time string is empty")
	}

	t, err := time.Parse(time.RFC3339Nano, timeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse time '%s': %w", timeStr, err)
	}

	return t, nil
}
