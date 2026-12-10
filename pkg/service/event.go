//=============================================================================
//===
//=== Copyright (C) 2025-present Andrea Carboni
//===
//=== This source code is licensed under the Elastic License 2.0 (ELv2) available at:
//=== https://github.com/algotiqa/docs/blob/main/LICENSE.md
//=== By using this file, you agree to the terms and conditions of that license.
//=============================================================================

package service

import (
	"log/slog"

	"github.com/algotiqa/core/auth"
	"github.com/algotiqa/core/dbms"
	"github.com/algotiqa/core/req"
	"github.com/algotiqa/core/ws"
	"github.com/algotiqa/event-store/pkg/business"
	"gorm.io/gorm"
)

//=============================================================================

type EventCountMessage struct {
	Count int64 `json:"count"`
}

//=============================================================================

func NewEventCountMessage(count int64) *EventCountMessage {
	return &EventCountMessage{
		Count: count,
	}
}

//=============================================================================

var eventHub = ws.NewHub()

//=============================================================================

func fireNewEventsCount(c *auth.Context) {
	count, err := getNewEventsCount(c)

	if err != nil {
		slog.Error("firstNewEventsCount: Cannot retrieve the new events count", "error", err.Error())
		return
	}

	eventHub.Send(c.Session.Username, NewEventCountMessage(count))
}

//=============================================================================

func getEvents(c *auth.Context) {
	err := dbms.RunInTransaction(func(tx *gorm.DB) error {
		list, err := business.GetEvents(tx, c)

		if err != nil {
			return err
		}

		return c.ReturnList(list, 0, len(*list), len(*list))
	})

	c.ReturnError(err)
}

//=============================================================================

func setEventsAsViewed(c *auth.Context) {
	ids, err := getEventIds(c)

	if err == nil {
		err = dbms.RunInTransaction(func(tx *gorm.DB) error {
			return business.SetEventsAsViewed(tx, c, ids)
		})
	}

	if err == nil {
		fireNewEventsCount(c)
	}

	c.ReturnError(err)
}

//=============================================================================

func deleteEvents(c *auth.Context) {
	ids, err := getEventIds(c)

	if err == nil {
		err = dbms.RunInTransaction(func(tx *gorm.DB) error {
			return business.DeleteEvents(tx, c, ids)
		})
	}

	if err == nil {
		fireNewEventsCount(c)
	}

	c.ReturnError(err)
}

//=============================================================================
//===
//=== Private functions
//===
//=============================================================================

func getEventIds(c *auth.Context) ([]uint, error) {
	ids, err := c.GetIdsFromUrl()

	if err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return nil, req.NewBadRequestError("Parameter 'id' is missing or empty")
	}

	return ids, nil
}

//=============================================================================

func getNewEventsCount(c *auth.Context) (int64, error) {
	var count int64

	err := dbms.RunInTransaction(func(tx *gorm.DB) error {
		var err error
		count, err = business.GetNewEventsCount(tx, c)
		return err
	})

	return count, err
}

//=============================================================================
