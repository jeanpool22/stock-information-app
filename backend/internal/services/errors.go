package services

import "errors"

var (
	ErrTickerNotFound    = errors.New("ticker not found")
	ErrTickerNotEligible = errors.New("ticker not eligible for recommendation")
	ErrStockNotFound     = errors.New("stock not found")
	ErrInvalidLimit      = errors.New("invalid limit parameter")
	ErrInvalidOffset     = errors.New("invalid offset parameter")
	ErrInvalidScore      = errors.New("invalid score parameter")
)
