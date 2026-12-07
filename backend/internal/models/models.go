// Package models berisi representasi tabel database.
// Nama kolom mengikuti skema PostgreSQL milik backend Spring Boot asli
// (Hibernate naming: camelCase -> snake_case).
package models

import (
	"encoding/json"
	"strconv"
	"time"
)

// User meniru entity com.grash.model.User (kolom yang relevan untuk auth).
type User struct {
	ID          int64      `json:"id" db:"id"`
	Email       string     `json:"email" db:"email"`
	Username    string     `json:"username" db:"username"`
	Password    string     `json:"-" db:"password"`
	FirstName   string     `json:"firstName" db:"first_name"`
	LastName    string     `json:"lastName" db:"last_name"`
	Phone       *string    `json:"phone" db:"phone"`
	JobTitle    *string    `json:"jobTitle" db:"job_title"`
	Enabled     bool       `json:"enabled" db:"enabled"`
	OwnsCompany bool       `json:"ownsCompany" db:"owns_company"`
	CompanyID   *int64     `json:"companyId" db:"company_id"`
	RoleID      *int64     `json:"roleId" db:"role_id"`
	LastLogin   *time.Time `json:"lastLogin" db:"last_login"`
	CreatedAt   time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time  `json:"updatedAt" db:"updated_at"`
}

// WorkOrderStatus meniru enum Status pada work order.
type WorkOrderStatus string

const (
	WorkOrderOpen       WorkOrderStatus = "OPEN"
	WorkOrderInProgress WorkOrderStatus = "IN_PROGRESS"
	WorkOrderOnHold     WorkOrderStatus = "ON_HOLD"
	WorkOrderComplete   WorkOrderStatus = "COMPLETE"
)

// WorkOrder meniru entity com.grash.model.WorkOrder (+ induk WorkOrderBase).
type WorkOrder struct {
	ID            int64           `json:"id" db:"id"`
	CustomID      *string         `json:"customId" db:"custom_id"`
	Title         string          `json:"title" db:"title"`
	Description   string          `json:"description" db:"description"`
	Status        WorkOrderStatus `json:"status" db:"status"`
	Priority      string          `json:"priority" db:"priority"`
	Archived      bool            `json:"archived" db:"archived"`
	DueDate       *time.Time      `json:"dueDate" db:"due_date"`
	CompletedOn   *time.Time      `json:"completedOn" db:"completed_on"`
	CompletedBy   *int64          `json:"completedBy" db:"completed_by_id"`
	AssetID       *int64          `json:"assetId" db:"asset_id"`
	LocationID    *int64          `json:"locationId" db:"location_id"`
	PrimaryUserID *int64          `json:"assigneeId" db:"primary_user_id"`
	CreatedBy     *int64          `json:"createdBy" db:"created_by"`
	CreatedAt     time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time       `json:"updatedAt" db:"updated_at"`
	WOType        *string         `json:"woType" db:"wo_type"`
	WOSource      *string         `json:"woSource" db:"wo_source"`
	RequestID     *int64          `json:"requestId" db:"request_id"`
	PMID          *int64          `json:"pmId" db:"pm_id"`
	ParentWOID    *int64          `json:"parentWoId" db:"parent_wo_id"`

	EstimatedStartDate *time.Time `json:"estimatedStartDate" db:"estimated_start_date"`
	EstimatedDuration  int        `json:"estimatedDuration" db:"estimated_duration"`
	RequiredSignature  bool       `json:"requiredSignature" db:"required_signature"`
	PublicToken        *string    `json:"publicToken" db:"public_token"`
}

// LoginRequest meniru UserLoginRequest.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse meniru com.grash.dto.AuthResponse.
type AuthResponse struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	TokenType    string    `json:"tokenType"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

// RefreshRequest untuk POST /auth/refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// Part meniru entity com.grash.model.Part.
// AssignedUser adalah mini user untuk relasi assignedTo.
type AssignedUser struct {
	ID        int64  `json:"id" db:"id"`
	FirstName string `json:"firstName" db:"first_name"`
	LastName  string `json:"lastName" db:"last_name"`
}

type Part struct {
	ID              int64          `json:"id" db:"id"`
	AssignedTo      []AssignedUser `json:"assignedTo" db:"-"`
	Name            string         `json:"name" db:"name"`
	Description     string         `json:"description" db:"description"`
	BarCode         string         `json:"barcode" db:"barcode"`
	Cost            float64        `json:"cost" db:"cost"`
	Quantity        float64        `json:"quantity" db:"quantity"`
	MinQuantity     float64        `json:"minQuantity" db:"min_quantity"`
	NonStock        bool           `json:"nonStock" db:"non_stock"`
	Area            string         `json:"area" db:"area"`
	AdditionalInfo  string         `json:"additionalInfos" db:"additional_infos"`
	Category        *string        `json:"category" db:"category"`
	CompanyID       *int64         `json:"companyId" db:"company_id"`
	CreatedBy       *int64         `json:"createdBy" db:"created_by"`
	CreatedAt       time.Time      `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time      `json:"updatedAt" db:"updated_at"`
	NeedsPerMachine *float64       `json:"needsPerMachine" db:"needs_per_machine"`
	MaxQuantity     *float64       `json:"maxQuantity" db:"max_quantity"`
	PhotoURL        *string        `json:"photoUrl" db:"photo_url"`
	DocURL          *string        `json:"docUrl" db:"doc_url"`
	Unit            *string        `json:"unit" db:"unit"`
	ImageID         *int64         `json:"imageId" db:"image_id"`
}

// PurchaseOrder meniru entity com.grash.model.PurchaseOrder.
type PurchaseOrder struct {
	ID         int64     `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Status     string    `json:"status" db:"status"`
	CategoryID *int64    `json:"categoryId" db:"category_id"`
	CompanyID  *int64    `json:"companyId" db:"company_id"`
	CreatedBy  *int64    `json:"createdBy" db:"created_by"`
	CreatedAt  time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt  time.Time `json:"updatedAt" db:"updated_at"`
	// Source: MANUAL (dibuat user) atau AUTO (dihasilkan sistem).
	Source string `json:"source" db:"source"`
	// Reference: acuan dokumen (mis. nomor PR dari stok menipis).
	Reference *string `json:"reference" db:"reference"`
	// Parts berisi item yang diminta.
	Parts []PurchaseOrderPart `json:"parts"`
}

// PurchaseOrderPart adalah item (sparepart) yang diminta pada PR.
type PurchaseOrderPart struct {
	ID              int64   `json:"id" db:"id"`
	PurchaseOrderID int64   `json:"purchaseOrderId" db:"purchase_order_id"`
	PartID          *int64  `json:"partId" db:"part_id"`
	Quantity        int     `json:"quantity" db:"quantity"`
	Notes           *string `json:"notes" db:"notes"`
	PartName        *string `json:"partName" db:"-"`
}

// ServiceRequest meniru entity com.grash.model.Request (extends WorkOrderBase).
type ServiceRequest struct {
	ID          int64     `json:"id" db:"id"`
	CustomID    string    `json:"customId" db:"custom_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	Cancelled   bool      `json:"cancelled" db:"cancelled"`
	Contact     string    `json:"contact" db:"contact"`
	AssetID     *int64    `json:"assetId" db:"asset_id"`
	LocationID  *int64    `json:"locationId" db:"location_id"`
	WorkOrderID *int64    `json:"workOrderId" db:"work_order_id"`
	CompanyID   *int64    `json:"companyId" db:"company_id"`
	CreatedBy   *int64    `json:"createdBy" db:"created_by"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`

	// Alasan penolakan (isi saat request dicancel/reject).
	CancellationReason *string `json:"cancellationReason" db:"cancellation_reason"`

	// Field lanjutan (dipakai form Request seperti pada Work Order).
	// Relasi hanya dikirim sebagai ID di JSON; bentuk objek {id,name}
	// ditambahkan oleh enrichRequests.
	Priority           string     `json:"priority"`
	DueDate            *time.Time `json:"dueDate"`
	EstimatedStartDate *time.Time `json:"estimatedStartDate"`
	EstimatedDuration  int        `json:"estimatedDuration"`
	RequiredSignature  bool       `json:"requiredSignature"`
	CategoryID         *int64     `json:"-"`
	PrimaryUserID      *int64     `json:"-"`
	TeamID             *int64     `json:"-"`
	ImageID            *int64     `json:"-"`
	RequestPortalID    *int64     `json:"-"`
}

// Checklist meniru entity com.grash.model.Checklist.
type Checklist struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Category    string    `json:"category" db:"category"`
	CompanyID   *int64    `json:"companyId" db:"company_id"`
	CreatedBy   *int64    `json:"createdBy" db:"created_by"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// Meter meniru entity com.grash.model.Meter.
type Meter struct {
	ID              int64     `json:"id" db:"id"`
	Name            string    `json:"name" db:"name"`
	Unit            string    `json:"unit" db:"unit"`
	UpdateFrequency int       `json:"updateFrequency" db:"update_frequency"`
	CategoryID      *int64    `json:"categoryId" db:"category_id"`
	AssetID         *int64    `json:"assetId" db:"asset_id"`
	LocationID      *int64    `json:"locationId" db:"location_id"`
	CompanyID       *int64    `json:"companyId" db:"company_id"`
	CreatedBy       *int64    `json:"createdBy" db:"created_by"`
	CreatedAt       time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`
}

// Comment meniru entity com.grash.model.Comment.
type Comment struct {
	ID          int64     `json:"id" db:"id"`
	Content     string    `json:"content" db:"content"`
	WorkOrderID *int64    `json:"workOrderId" db:"work_order_id"`
	UserID      *int64    `json:"userId" db:"user_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// FileRecord meniru entity com.grash.model.File.
type FileRecord struct {
	ID           int64     `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Path         string    `json:"path" db:"path"`
	Type         string    `json:"type" db:"type"`
	Hidden       bool      `json:"hidden" db:"hidden"`
	LinkedEntity string    `json:"linkedEntity,omitempty" db:"linked_entity"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

// MarshalJSON menambahkan "url" unduhan agar cocok dengan model File
// frontend (url: string) tanpa mengekspos path filesystem.
func (f FileRecord) MarshalJSON() ([]byte, error) {
	type alias FileRecord
	return json.Marshal(struct {
		alias
		URL string `json:"url"`
	}{alias: alias(f), URL: "/files/" + strconv.FormatInt(f.ID, 10) + "/download"})
}

// PreventiveMaintenance meniru entity com.grash.model.PreventiveMaintenance.
type PreventiveMaintenance struct {
	ID                 int64      `json:"id" db:"id"`
	CustomID           string     `json:"customId" db:"custom_id"`
	Name               string     `json:"name" db:"name"`
	Title              string     `json:"title" db:"title"`
	Description        string     `json:"description" db:"description"`
	Priority           *int       `json:"priority" db:"priority"`
	DueDate            *time.Time `json:"dueDate" db:"due_date"`
	EstimatedDuration  int        `json:"estimatedDuration" db:"estimated_duration"`
	RequiredSignature  bool       `json:"requiredSignature" db:"required_signature"`
	AssetID            *int64     `json:"assetId" db:"asset_id"`
	LocationID         *int64     `json:"locationId" db:"location_id"`
	PrimaryUserID      *int64     `json:"primaryUserId" db:"primary_user_id"`
	TeamID             *int64     `json:"teamId" db:"team_id"`
	CategoryID         *int64     `json:"categoryId" db:"category_id"`
	ImageID            *int64     `json:"imageId" db:"image_id"`
	ScheduleID         *int64     `json:"scheduleId" db:"schedule_id"`
	EstimatedStartDate *time.Time `json:"estimatedStartDate" db:"estimated_start_date"`
	FrequencyDays      *int       `json:"frequencyDays" db:"frequency_days"`
	CompanyID          *int64     `json:"companyId" db:"company_id"`
	CreatedBy          *int64     `json:"createdBy" db:"created_by"`
	CreatedAt          time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt          time.Time  `json:"updatedAt" db:"updated_at"`
}

// Team meniru entity com.grash.model.Team.
type Team struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CompanyID   *int64    `json:"companyId" db:"company_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// Vendor meniru entity com.grash.model.Vendor.
type Vendor struct {
	ID            int64     `json:"id" db:"id"`
	Name          string    `json:"name" db:"name"`
	Email         string    `json:"email" db:"email"`
	Phone         string    `json:"phone" db:"phone"`
	Address       string    `json:"address" db:"address"`
	Description   string    `json:"description" db:"description"`
	Scope         *string   `json:"scope" db:"scope"`
	ContactPerson *string   `json:"contactPerson" db:"contact_person"`
	CompanyID     *int64    `json:"companyId" db:"company_id"`
	CreatedAt     time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time `json:"updatedAt" db:"updated_at"`
}

// Customer meniru entity com.grash.model.Customer.
type Customer struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Email       string    `json:"email" db:"email"`
	Phone       string    `json:"phone" db:"phone"`
	Address     string    `json:"address" db:"address"`
	Description string    `json:"description" db:"description"`
	CompanyID   *int64    `json:"companyId" db:"company_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// Notification meniru entity com.grash.model.Notification.
type Notification struct {
	ID         int64     `json:"id" db:"id"`
	Message    string    `json:"message" db:"message"`
	Seen       bool      `json:"seen" db:"seen"`
	Type       string    `json:"type" db:"type"`
	ResourceID *int64    `json:"resourceId" db:"resource_id"`
	UserID     *int64    `json:"userId" db:"user_id"`
	CreatedAt  time.Time `json:"createdAt" db:"created_at"`
}

// Role meniru entity com.grash.model.Role.
type Role struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CompanyID   *int64    `json:"companyId" db:"company_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// Company meniru entity com.grash.model.Company.
type Company struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

// CustomField meniru entity com.grash.model.CustomField.
type CustomField struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Type      string    `json:"type" db:"type"`
	Required  bool      `json:"required" db:"required"`
	CompanyID *int64    `json:"companyId" db:"company_id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

// Labor meniru entity com.grash.model.Labor.
type Labor struct {
	ID          int64     `json:"id" db:"id"`
	Hours       float64   `json:"hours" db:"hours"`
	WorkOrderID *int64    `json:"workOrderId" db:"work_order_id"`
	UserID      *int64    `json:"userId" db:"user_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// Task meniru entity com.grash.model.Task.
type Task struct {
	ID                int64     `json:"id" db:"id"`
	Label             string    `json:"label" db:"label"`
	Type              string    `json:"type" db:"type"`
	Value             string    `json:"value" db:"value"`
	WorkOrderID       *int64    `json:"workOrderId" db:"work_order_id"`
	PreventiveMaintID *int64    `json:"preventiveMaintenanceId" db:"preventive_maintenance_id"`
	CreatedAt         time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt         time.Time `json:"updatedAt" db:"updated_at"`
}

// Reading meniru entity com.grash.model.Reading.
type Reading struct {
	ID        int64     `json:"id" db:"id"`
	Value     float64   `json:"value" db:"value"`
	MeterID   *int64    `json:"meterId" db:"meter_id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

// AssetDowntime meniru entity com.grash.model.AssetDowntime.
type AssetDowntime struct {
	ID        int64      `json:"id" db:"id"`
	StartsAt  *time.Time `json:"startsAt" db:"starts_at"`
	EndsAt    *time.Time `json:"endsAt" db:"ends_at"`
	AssetID   *int64     `json:"assetId" db:"asset_id"`
	CreatedAt time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time  `json:"updatedAt" db:"updated_at"`
}

// WorkOrderHistory meniru entity com.grash.model.WorkOrderHistory.
type WorkOrderHistory struct {
	ID          int64     `json:"id" db:"id"`
	Action      string    `json:"action" db:"action"`
	WorkOrderID *int64    `json:"workOrderId" db:"work_order_id"`
	UserID      *int64    `json:"userId" db:"user_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

// AdditionalCost meniru entity com.grash.model.AdditionalCost.
type AdditionalCost struct {
	ID          int64     `json:"id" db:"id"`
	Description string    `json:"description" db:"description"`
	Cost        float64   `json:"cost" db:"cost"`
	WorkOrderID *int64    `json:"workOrderId" db:"work_order_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// PartQuantity meniru entity com.grash.model.PartQuantity.
type PartQuantity struct {
	ID              int64     `json:"id" db:"id"`
	Quantity        float64   `json:"quantity" db:"quantity"`
	PartID          *int64    `json:"partId" db:"part_id"`
	WorkOrderID     *int64    `json:"workOrderId" db:"work_order_id"`
	PurchaseOrderID *int64    `json:"purchaseOrderId" db:"purchase_order_id"`
	CreatedAt       time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`
}

// Relation meniru entity com.grash.model.Relation.
type Relation struct {
	ID          int64     `json:"id" db:"id"`
	Type        string    `json:"type" db:"type"`
	WorkOrderID *int64    `json:"workOrderId" db:"work_order_id"`
	RelatedID   *int64    `json:"relatedId" db:"related_id"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

// Asset meniru entity com.grash.model.Asset (kolom inti; relasi nested
// seperti assignedTo/teams/files dipetakan terpisah di modulnya sendiri).
// Kolom mengikuti skema PostgreSQL hasil migrasi Liquibase backend asli.
type Asset struct {
	ID              int64      `json:"id" db:"id"`
	CustomID        string     `json:"customId" db:"custom_id"`
	Name            string     `json:"name" db:"name"`
	Description     string     `json:"description" db:"description"`
	BarCode         string     `json:"barCode" db:"bar_code"`
	NFCID           string     `json:"nfcId" db:"nfc_id"`
	Area            string     `json:"area" db:"area"`
	Archived        bool       `json:"archived" db:"archived"`
	SerialNumber    string     `json:"serialNumber" db:"serial_number"`
	Model           string     `json:"model" db:"model"`
	Status          string     `json:"status" db:"status"`
	Power           string     `json:"power" db:"power"`
	Manufacturer    string     `json:"manufacturer" db:"manufacturer"`
	AcquisitionCost *float64   `json:"acquisitionCost" db:"acquisition_cost"`
	AdditionalInfos string     `json:"additionalInfos" db:"additional_infos"`
	InServiceDate   *time.Time `json:"inServiceDate" db:"in_service_date"`
	WarrantyExpDate *time.Time `json:"warrantyExpirationDate" db:"warranty_expiration_date"`
	LocationID      *int64     `json:"locationId" db:"location_id"`
	ParentAssetID   *int64     `json:"parentAssetId" db:"parent_asset_id"`
	CategoryID      *int64     `json:"categoryId" db:"category_id"`
	PrimaryUserID   *int64     `json:"primaryUserId" db:"primary_user_id"`
	CompanyID       *int64     `json:"companyId" db:"company_id"`
	CreatedBy       *int64     `json:"createdBy" db:"created_by"`
	CreatedAt       time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time  `json:"updatedAt" db:"updated_at"`
	KodeBM          string     `json:"kodeBm" db:"kode_bm"`
	// AssetType: MACHINE (mesin) atau TOOL (alat).
	AssetType string `json:"assetType" db:"asset_type"`
	ImageID   *int64 `json:"imageId" db:"image_id"`
}

// Location meniru entity com.grash.model.Location.
// Catatan: tabel location TIDAK punya kolom archived (delete = hard delete,
// sama seperti LocationService.deleteByIdAndUser pada backend asli).
type Location struct {
	ID               int64     `json:"id" db:"id"`
	CustomID         string    `json:"customId" db:"custom_id"`
	Name             string    `json:"name" db:"name"`
	Address          string    `json:"address" db:"address"`
	Latitude         *float64  `json:"latitude" db:"latitude"`
	Longitude        *float64  `json:"longitude" db:"longitude"`
	ParentLocationID *int64    `json:"parentLocationId" db:"parent_location_id"`
	CompanyID        *int64    `json:"companyId" db:"company_id"`
	CreatedBy        *int64    `json:"createdBy" db:"created_by"`
	CreatedAt        time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time `json:"updatedAt" db:"updated_at"`
}
