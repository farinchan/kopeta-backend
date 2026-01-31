package dto

import (
	"time"
)

// ===== Setting DTOs =====

type CreateSettingRequest struct {
	OutletID uint   `json:"outlet_id" binding:"required" example:"1"`
	Key      string `json:"key" binding:"required,min=1,max=255" example:"tax_rate"`
	Value    string `json:"value" binding:"required" example:"10"`
}

type UpdateSettingRequest struct {
	Value string `json:"value" binding:"required" example:"11"`
}

type SettingResponse struct {
	ID        uint            `json:"id" example:"1"`
	OutletID  uint            `json:"outlet_id" example:"1"`
	Key       string          `json:"key" example:"tax_rate"`
	Value     string          `json:"value" example:"10"`
	Outlet    *OutletResponse `json:"outlet,omitempty"`
	CreatedAt time.Time       `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time       `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

type BulkSettingRequest struct {
	OutletID uint              `json:"outlet_id" binding:"required" example:"1"`
	Settings map[string]string `json:"settings" binding:"required"`
}

// ===== Printer DTOs =====

type CreatePrinterRequest struct {
	OutletID       uint   `json:"outlet_id" binding:"required" example:"1"`
	Name           string `json:"name" binding:"required,min=2,max=255" example:"Main Printer"`
	ConnectionType string `json:"connection_type" binding:"required,oneof=usb bluetooth wifi network" example:"network"`
	MACAddress     string `json:"mac_address" binding:"omitempty,max=50" example:"00:11:22:33:44:55"`
	IPAddress      string `json:"ip_address" binding:"omitempty,max=50" example:"192.168.1.100"`
	PaperWidth     int    `json:"paper_width" binding:"omitempty,oneof=58 80" example:"80"`
	Default        bool   `json:"default" example:"true"`
}

type UpdatePrinterRequest struct {
	Name           string `json:"name" binding:"omitempty,min=2,max=255" example:"Main Printer Updated"`
	ConnectionType string `json:"connection_type" binding:"omitempty,oneof=usb bluetooth wifi network" example:"wifi"`
	MACAddress     string `json:"mac_address" binding:"omitempty,max=50" example:"00:11:22:33:44:66"`
	IPAddress      string `json:"ip_address" binding:"omitempty,max=50" example:"192.168.1.101"`
	PaperWidth     int    `json:"paper_width" binding:"omitempty,oneof=58 80" example:"80"`
	Default        *bool  `json:"default" example:"false"`
}

type PrinterResponse struct {
	ID             uint            `json:"id" example:"1"`
	OutletID       uint            `json:"outlet_id" example:"1"`
	Name           string          `json:"name" example:"Main Printer"`
	ConnectionType string          `json:"connection_type" example:"network"`
	MACAddress     string          `json:"mac_address" example:"00:11:22:33:44:55"`
	IPAddress      string          `json:"ip_address" example:"192.168.1.100"`
	PaperWidth     int             `json:"paper_width" example:"80"`
	Default        bool            `json:"default" example:"true"`
	Outlet         *OutletResponse `json:"outlet,omitempty"`
	CreatedAt      time.Time       `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt      time.Time       `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

type TestPrinterRequest struct {
	PrinterID uint `json:"printer_id" binding:"required" example:"1"`
}
