package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jcortesg/stock-information-app/backend/pkg/client"
)

type Stock struct {
	ID        uuid.UUID `db:"id" json:"id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`

	Ticker        string     `db:"ticker" json:"ticker"`
	CompanyName   string     `db:"company_name" json:"company_name"`
	TargetFrom    *float64   `db:"target_from" json:"target_from,omitempty"`
	TargetTo      *float64   `db:"target_to" json:"target_to,omitempty"`
	AnalystFirm   *string    `db:"analyst_firm" json:"analyst_firm,omitempty"`
	Action        *string    `db:"action" json:"action,omitempty"`
	RatingPrior   *string    `db:"rating_prior" json:"rating_prior,omitempty"`
	RatingCurrent *string    `db:"rating_current" json:"rating_current,omitempty"`
	PublishedAt   *time.Time `db:"published_at" json:"published_at,omitempty"`

	ExternalID *string `db:"external_id" json:"external_id,omitempty"`
	RawData    []byte  `db:"raw_data" json:"-"`
}

func (s *Stock) Validate() error {
	if s.Ticker == "" {
		return errors.New("ticker is required")
	}

	if s.CompanyName == "" {
		return errors.New("company_name is required")
	}

	if len(s.Ticker) > 10 {
		return errors.New("ticker must be 10 characters or less")
	}

	if len(s.CompanyName) > 255 {
		return errors.New("company_name must be 255 characters or less")
	}

	return nil
}

func (s *Stock) String() string {
	action := "N/A"
	if s.Action != nil {
		action = *s.Action
	}
	return fmt.Sprintf("Stock{Ticker: %s, Company: %s, Action: %s}",
		s.Ticker, s.CompanyName, action)
}

func FromExternalStock(ext *client.ExternalStock) (*Stock, error) {
	if ext.Ticker == "" {
		return nil, fmt.Errorf("ticker is required")
	}
	if ext.Company == "" {
		return nil, fmt.Errorf("company name is required")
	}

	stock := &Stock{
		ID:          uuid.New(),
		Ticker:      ext.Ticker,
		CompanyName: ext.Company,
	}

	if ext.TargetFrom != "" {
		price, err := parsePriceString(ext.TargetFrom)
		if err != nil {
			return nil, fmt.Errorf("failed to parse target_from: %w", err)
		}
		stock.TargetFrom = &price
	}

	if ext.TargetTo != "" {
		price, err := parsePriceString(ext.TargetTo)
		if err != nil {
			return nil, fmt.Errorf("failed to parse target_to: %w", err)
		}
		stock.TargetTo = &price
	}

	if ext.Brokerage != "" {
		stock.AnalystFirm = &ext.Brokerage
	}

	if ext.Action != "" {
		stock.Action = &ext.Action
	}
	if ext.RatingFrom != "" {
		stock.RatingPrior = &ext.RatingFrom
	}
	if ext.RatingTo != "" {
		stock.RatingCurrent = &ext.RatingTo
	}

	if ext.Time != "" {
		parsedTime, err := parseTimeString(ext.Time)
		if err != nil {
			return nil, fmt.Errorf("failed to parse time: %w", err)
		}
		stock.PublishedAt = &parsedTime
	}

	externalID := generateExternalID(ext.Ticker, ext.Time)
	stock.ExternalID = &externalID

	rawData, err := json.Marshal(ext)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal raw_data: %w", err)
	}
	stock.RawData = rawData

	return stock, nil
}

func parsePriceString(priceStr string) (float64, error) {
	if priceStr == "" {
		return 0, nil
	}

	cleaned := strings.TrimSpace(priceStr)
	cleaned = strings.TrimPrefix(cleaned, "$")
	cleaned = strings.TrimSpace(cleaned)
	cleaned = strings.ReplaceAll(cleaned, ",", "")

	price, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid price format: %w", err)
	}

	return price, nil
}

func parseTimeString(timeStr string) (time.Time, error) {
	if timeStr == "" {
		return time.Time{}, fmt.Errorf("time string is empty")
	}

	t, err := time.Parse(time.RFC3339Nano, timeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid time format: %w", err)
	}

	return t, nil
}

func generateExternalID(ticker, timeStr string) string {
	t, err := parseTimeString(timeStr)
	if err != nil {
		t = time.Now()
	}

	return fmt.Sprintf("%s-%d", ticker, t.Unix())
}
