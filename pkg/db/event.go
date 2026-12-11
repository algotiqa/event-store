//=============================================================================
//===
//=== Copyright (C) 2025-present Andrea Carboni
//===
//=== This source code is licensed under the Elastic License 2.0 (ELv2) available at:
//=== https://github.com/algotiqa/docs/blob/main/LICENSE.md
//=== By using this file, you agree to the terms and conditions of that license.
//=============================================================================

package db

import (
	"time"

	"github.com/algotiqa/core/req"
	"gorm.io/gorm"
)

//=============================================================================

func GetNewEventsCount(tx *gorm.DB, username string) (int64, error) {
	var count int64

	var filter = "username = ? AND viewed = 0"
	res := tx.Model(&Event{}).Where(filter, username).Count(&count)

	if res.Error != nil {
		return 0, req.NewServerErrorByError(res.Error)
	}

	return count, nil
}

//=============================================================================

func GetEvents(tx *gorm.DB, username string, limit int) (*[]Event, error) {
	var list []Event

	filter := map[string]any{}
	filter["username"] = username

	res := tx.Where(filter).Order("event_date desc").Limit(limit).Find(&list)

	if res.Error != nil {
		return nil, req.NewServerErrorByError(res.Error)
	}

	return &list, nil
}

//=============================================================================

func AddEvent(tx *gorm.DB, e *Event) error {
	return tx.Create(e).Error
}

//=============================================================================

func SetEventsAsViewed(tx *gorm.DB, username string, ids []uint) error {
	return tx.Model(&Event{}).Where("username = ? AND id IN ?", username, ids).Update("viewed", true).Error
}

//=============================================================================

func DeleteEvents(tx *gorm.DB, username string, ids []uint) error {
	return tx.Delete(&Event{}, "username = ? AND id IN ?", username, ids).Error
}

//=============================================================================

func PurgeEvents(tx *gorm.DB, date time.Time) (int64, error) {
	tx = tx.Delete(&Event{}, "event_date <= ?", date)

	return tx.RowsAffected, tx.Error
}

//=============================================================================
