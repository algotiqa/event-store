//=============================================================================
//===
//=== Copyright (C) 2026-present Andrea Carboni
//===
//=== This source code is licensed under the Elastic License 2.0 (ELv2) available at:
//=== https://github.com/algotiqa/docs/blob/main/LICENSE.md
//=== By using this file, you agree to the terms and conditions of that license.
//=============================================================================

package websocket

import "github.com/algotiqa/core/ws"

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

var EventCountHub = ws.NewHub()

//=============================================================================
