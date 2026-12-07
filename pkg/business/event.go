//=============================================================================
//===
//=== Copyright (C) 2025-present Andrea Carboni
//===
//=== This source code is licensed under the Elastic License 2.0 (ELv2) available at:
//=== https://github.com/algotiqa/docs/blob/main/LICENSE.md
//=== By using this file, you agree to the terms and conditions of that license.
//=============================================================================

package business

import (
	"github.com/algotiqa/core/auth"
	"github.com/algotiqa/event-store/pkg/db"
	"gorm.io/gorm"
)

//=============================================================================

func GetNewEventsCount(tx *gorm.DB, c *auth.Context) (int64, error) {
	return db.GetNewEventsCount(tx, c.Session.Username)
}

//=============================================================================

func GetEvents(tx *gorm.DB, c *auth.Context) (*[]db.Event, error) {
	return db.GetEvents(tx, c.Session.Username, 1000)
}

//=============================================================================

func SetEventsAsViewed(tx *gorm.DB, c *auth.Context, ids []uint) error {
	return db.SetEventsAsViewed(tx, c.Session.Username, ids)
}

//=============================================================================

func DeleteEvents(tx *gorm.DB, c *auth.Context, ids []uint) error {
	return db.DeleteEvents(tx, c.Session.Username, ids)
}

//=============================================================================
