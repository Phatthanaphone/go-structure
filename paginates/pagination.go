package paginates

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PaginateRequest holds pagination and filter parameters
type PaginateRequest struct {
	Limit     int    `json:"limit"`
	Page      int    `json:"page"`
	Status    string `json:"status"`
	Search    string `json:"search"`
	OrderBy   string `json:"order_by"`
	SortBy    string `json:"sort_by"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	UserID    string `json:"user_id"`
}

// PaginatedResponse is the full API response for paginated data
// Format: { success, message, pagination: { total_items, items_per_page, current_page, total_pages, next_page, previous_page }, data, errors: null }
type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	Pagination Pagination  `json:"pagination"`
	Data       interface{} `json:"data"`
	Errors     interface{} `json:"errors"`
}

// Pagination holds page information
type Pagination struct {
	TotalItems   int  `json:"total_items"`
	ItemsPerPage int  `json:"items_per_page"`
	CurrentPage  int  `json:"current_page"`
	TotalPages   int  `json:"total_pages"`
	NextPage     int  `json:"next_page"`
	PreviousPage *int `json:"previous_page"`
}

// Paginate applies limit, offset, and preload to the DB query
func Paginate(db *gorm.DB, paginate PaginateRequest, resultModel interface{}) (*PaginatedResponse, error) {
	if paginate.Limit <= 0 {
		paginate.Limit = 10
	}
	if paginate.Page <= 0 {
		paginate.Page = 1
	}

	var total int64
	db.Count(&total)
	totalPages := (int(total) + paginate.Limit - 1) / paginate.Limit
	offset := (paginate.Page - 1) * paginate.Limit

	result := db.Limit(paginate.Limit).
		Offset(offset).Preload(clause.Associations).Find(resultModel)
	if result.Error != nil {
		return nil, result.Error
	}

	nextPage := paginate.Page + 1
	if nextPage > totalPages {
		nextPage = 0
	}

	var previousPage *int
	if paginate.Page > 1 {
		prev := paginate.Page - 1
		previousPage = &prev
	}

	response := &PaginatedResponse{
		Success: true,
		Message: "Data retrieved successfully",
		Pagination: Pagination{
			TotalItems:   int(total),
			ItemsPerPage: paginate.Limit,
			CurrentPage:  paginate.Page,
			TotalPages:   totalPages,
			NextPage:     nextPage,
			PreviousPage: previousPage,
		},
		Data:   resultModel,
		Errors: nil,
	}
	return response, nil
}
