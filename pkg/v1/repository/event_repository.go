package repository

import (
	"fmt"

	"github.com/berrybytes/01cloud-status/pkg/v1/models"
)

type IEvents interface {
	StoreEvent(eventLog *models.EventLogs) error
	GetEvents(queryParams models.QueryParams) ([]models.EventLogs, int64, error)
}

func (r *Repository) StoreEvent(eventLog *models.EventLogs) error {
	err := r.db.Model(&models.EventLogs{}).Create(eventLog).Error
	// fmt.Println("Saved Event: ", eventLog)
	return err
}

func (r *Repository) GetEvents(queryParams models.QueryParams) ([]models.EventLogs, int64, error) {
	var count int64 = 0
	var eventLogs []models.EventLogs

	query := r.db.Model(&models.EventLogs{})
	query = query.Where("reason = ? OR reason = ?", "Killing", "Started")

	if queryParams.StartDate != "" && queryParams.EndDate != "" {
		// query = query.Where("first_timestamp BETWEEN ? AND ?", queryParams.StartDate, queryParams.EndDate)
		startOfDay := queryParams.StartDate + "T00:00:00"
		endOfDay := queryParams.EndDate + "T23:59:59"
		query = query.Where("first_timestamp BETWEEN ? AND ?", startOfDay, endOfDay)
	}

	if queryParams.ServiceName != "" && queryParams.ServiceName != "all" {
		query = query.Where("name = ?", queryParams.ServiceName)
	} else if queryParams.QueryText != "" {
		query = query.Where("name LIKE ? OR reason LIKE ? OR message LIKE ?", "%"+queryParams.QueryText+"%", "%"+queryParams.QueryText+"%", "%"+queryParams.QueryText+"%")
	}

	query.Count(&count)

	err := query.Order("id DESC").Limit(int(queryParams.Limit)).Offset(int((queryParams.Page - 1) * queryParams.Limit)).Find(&eventLogs).Error
	if err != nil {
		fmt.Println("Error: ", err)
		return nil, 0, err
	}

	// fmt.Println("Query: ", queryParams)
	// fmt.Println("Count: ", count)
	return eventLogs, count, nil
}

// func (r *Repository) GetEvents(queryParams models.QueryParams) ([]models.EventLogs, uint, uint, bool, bool, error) {
// 	var eventLogs []models.EventLogs
// 	hasNextPage := false
// 	hasPrevPage := false

// 	var nextCursor uint
// 	var prevCursor uint

// 	query := r.db

// 	if queryParams.ServiceName != "" {
// 		query = query.Where("name = ?", queryParams.ServiceName)
// 	} else if queryParams.QueryText != "" {
// 		query = query.Where("name LIKE ?", "%"+queryParams.QueryText+"%")
// 	}

// 	if queryParams.StartDate != "" && queryParams.EndDate != "" {
// 		startOfDay := queryParams.StartDate + "T00:00:00"
// 		endOfDay := queryParams.EndDate + "T23:59:59"
// 		// fmt.Println("Start Date: ", queryParams.StartDate, "End Date: ", queryParams.EndDate)
// 		query = query.Where("first_timestamp BETWEEN ? AND ?", startOfDay, endOfDay)
// 	}

// 	if queryParams.Dir == "next" {
// 		query = query.Order("id DESC")
// 		if queryParams.Cursor > 0 {
// 			query = query.Where("id < ?", queryParams.Cursor)
// 		}
// 	} else if queryParams.Dir == "prev" {
// 		query = query.Order("id ASC") // Order ascending to get earlier records
// 		if queryParams.Cursor > 0 {
// 			query = query.Where("id > ?", queryParams.Cursor)
// 		}

// 		query = query.Where("id > ?", queryParams.Cursor)
// 	}

// 	if err := query.Limit(queryParams.Limit + 1).Find(&eventLogs).Error; err != nil {
// 		return nil, 0, 0, false, false, err
// 	}

// 	if len(eventLogs) > queryParams.Limit {
// 		if queryParams.Dir == "next" {
// 			hasNextPage = true
// 		} else if queryParams.Dir == "prev" {
// 			hasPrevPage = true
// 		}
// 		eventLogs = eventLogs[:queryParams.Limit]
// 	}

// 	if queryParams.Dir == "prev" {
// 		// Reverse the results to maintain consistent descending order on the frontend
// 		for i, j := 0, len(eventLogs)-1; i < j; i, j = i+1, j-1 {
// 			eventLogs[i], eventLogs[j] = eventLogs[j], eventLogs[i]
// 		}
// 	}

// 	if len(eventLogs) > 0 {
// 		nextCursor = eventLogs[len(eventLogs)-1].ID
// 		prevCursor = eventLogs[0].ID
// 	}

// 	if queryParams.Dir == "prev" && queryParams.Cursor > 0 {
// 		hasNextPage = true
// 	} else if queryParams.Dir == "next" && queryParams.Cursor > 0 {
// 		hasPrevPage = true
// 	}

// 	return eventLogs, nextCursor, prevCursor, hasNextPage, hasPrevPage, nil
// }
