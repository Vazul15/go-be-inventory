package model

import "errors"

var (
	ErrInvalidReceipt  = errors.New("invalid stock receipt")
	ErrReceiptNotFound = errors.New("stock receipt not found")
	ErrPackNotFound    = errors.New("product pack not found")
	ErrNotFound        = errors.New("product or pack not found")
	ErrInvalidPack     = errors.New("invalid pack")
)
