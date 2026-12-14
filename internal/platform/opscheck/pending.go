package opscheck

import "database/sql"

type Pending struct {
	Module       string
	ID           int64
	ConnectionID int64
	CreatedAt    int64
}

type PendingHandler func(Pending)

func (handler PendingHandler) AfterInsert(result sql.Result, module, status string, connectionID, createdAt int64) (int64, error) {
	id, err := result.LastInsertId()
	if err == nil && status == "pending" && handler != nil {
		handler(Pending{Module: module, ID: id, ConnectionID: connectionID, CreatedAt: createdAt})
	}
	return id, err
}
