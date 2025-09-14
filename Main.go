package main

import (
	""
	"encoding/json"
	"fmt"
	"io/ioutil"
	"time"
)

type StatusState int

const (
	toDo StatusState = iota
	inProgress
	done
)

type Task struct {
	Id          int64       `json:"id"`
	Description string      `json:"description"`
	Status      StatusState `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}
