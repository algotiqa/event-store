//=============================================================================
//===
//=== Copyright (C) 2024-present Andrea Carboni
//===
//=== This source code is licensed under the Elastic License 2.0 (ELv2) available at:
//=== https://github.com/algotiqa/docs/blob/main/LICENSE.md
//=== By using this file, you agree to the terms and conditions of that license.
//=============================================================================

package eventpurger

import (
	"log/slog"
	"time"

	"github.com/algotiqa/core/dbms"
	"github.com/algotiqa/event-store/pkg/app"
	"github.com/algotiqa/event-store/pkg/db"
	"gorm.io/gorm"
)

//=============================================================================

func Init(cfg *app.Config) *time.Ticker {
	ticker := time.NewTicker(24 * time.Hour)

	go func() {
		//--- Wait 10 secs to allow the system to boot properly
		time.Sleep(10 * time.Second)
		run(cfg)

		for range ticker.C {
			run(cfg)
		}
	}()

	return ticker
}

//=============================================================================

func run(cfg *app.Config) {
	date := time.Now().AddDate(0, 0, -30)
	slog.Info("EventPurger: Purging old events", "date", date)
	start := time.Now()

	var rows int64

	err := dbms.RunInTransaction(func(tx *gorm.DB) error {
		var err error
		rows,err = db.PurgeEvents(tx, date)
		return err
	})

	if err != nil {
		slog.Error("EventPurger: Cannot purge events! Retrying next time", "error", err)
	} else {
		duration := time.Now().Sub(start).Seconds()
		slog.Info("EventPurger: Ended", "seconds", duration, "rows", rows)
	}
}

//=============================================================================
