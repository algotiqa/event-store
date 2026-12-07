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
	"github.com/algotiqa/core/auth"
	"github.com/algotiqa/core/dbms"
	"github.com/algotiqa/event-store/pkg/business"
	"gorm.io/gorm"
)

//=============================================================================

func GetNewEventsCount(c *auth.Context) {
	err := dbms.RunInTransaction(func(tx *gorm.DB) error {
		res, err := business.GetNewEventsCount(tx, c)

		if err != nil {
			return err
		}

		return c.ReturnObject(res)
	})

	c.ReturnError(err)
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
	ids,err := c.GetIdsFromUrl()

	if err == nil {
		err = dbms.RunInTransaction(func(tx *gorm.DB) error {
			return business.SetEventsAsViewed(tx, c, ids)
		})
	}

	c.ReturnError(err)
}

//=============================================================================

func deleteEvents(c *auth.Context) {
	ids,err := c.GetIdsFromUrl()

	if err == nil {
		err = dbms.RunInTransaction(func(tx *gorm.DB) error {
			return business.DeleteEvents(tx, c, ids)
		})
	}

	c.ReturnError(err)
}

//=============================================================================
